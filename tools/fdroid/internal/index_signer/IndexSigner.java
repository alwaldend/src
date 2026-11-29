package fdroid;

import alwaldend.signing.TransitSigner;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.CodeSigner;
import java.security.GeneralSecurityException;
import java.security.InvalidKeyException;
import java.security.MessageDigest;
import java.security.PrivateKey;
import java.security.Provider;
import java.security.PublicKey;
import java.security.Signature;
import java.security.SignatureException;
import java.security.SignatureSpi;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.util.List;
import java.util.jar.JarEntry;
import java.util.jar.JarFile;
import java.util.jar.JarOutputStream;
import java.util.zip.ZipFile;
import jdk.security.jarsigner.JarSigner;

/** Packages F-Droid indexes with signatures from a Vault Transit key. */
public final class IndexSigner {
  private static final int MAX_ENTRY_BYTES = 32 * 1024 * 1024;

  private IndexSigner() {}

  public static void main(String[] args) throws Exception {
    if (args.length == 3 && args[0].equals("verify")) {
      verifyEntry(Path.of(args[2]), readCertificate(Path.of(args[1])));
      return;
    }
    if (args.length == 5 && args[0].equals("sign")) {
      X509Certificate certificate = readCertificate(Path.of(args[1]));
      signEntry(Path.of(args[4]), certificate, new TransitProvider(args[2], args[3], certificate));
      return;
    }
    throw new IllegalArgumentException(
        "expected sign CERTIFICATE VAULT SIGN_PATH REPOSITORY or verify CERTIFICATE ENTRY_JAR");
  }

  private static X509Certificate readCertificate(Path path)
      throws IOException, GeneralSecurityException {
    try (InputStream input = Files.newInputStream(path)) {
      return (X509Certificate) CertificateFactory.getInstance("X.509").generateCertificate(input);
    }
  }

  private static void signEntry(Path repo, X509Certificate certificate, Provider provider)
      throws IOException, GeneralSecurityException {
    Files.deleteIfExists(repo.resolve("index_unsigned.jar"));
    Files.deleteIfExists(repo.resolve("index.xml"));
    Files.deleteIfExists(repo.resolve("index-v1.json"));
    signEntryJar(repo, signer(certificate, provider));
    verifyEntry(repo.resolve("entry.jar"), certificate);
  }

  private static JarSigner signer(X509Certificate certificate, Provider provider)
      throws GeneralSecurityException {
    var chain = CertificateFactory.getInstance("X.509").generateCertPath(List.of(certificate));
    return new JarSigner.Builder(new TransitPrivateKey(), chain)
        .digestAlgorithm("SHA-256")
        .signatureAlgorithm("SHA256withRSA", provider)
        .signerName("FDROID")
        .build();
  }

  private static void signEntryJar(Path repo, JarSigner signer) throws IOException {
    Path unsigned = Files.createTempFile(repo.getParent(), "unsigned-index-", ".jar");
    try {
      try (var jar = new JarOutputStream(Files.newOutputStream(unsigned))) {
        jar.putNextEntry(new JarEntry("entry.json"));
        Files.copy(repo.resolve("entry.json"), jar);
        jar.closeEntry();
      }
      signJar(unsigned, repo.resolve("entry.jar"), signer);
    } finally {
      Files.deleteIfExists(unsigned);
    }
  }

  private static void signJar(Path source, Path target, JarSigner signer) throws IOException {
    try (var jar = new ZipFile(source.toFile());
        var output = Files.newOutputStream(target)) {
      signer.sign(jar, output);
    }
  }

  private static void verifyEntry(Path file, X509Certificate certificate) throws IOException {
    try (var jar = new JarFile(file.toFile(), true)) {
      if (jar.stream().filter(entry -> entry.getName().equals("entry.json")).count() != 1) {
        throw new SecurityException("entry.jar must contain exactly one entry.json");
      }
      JarEntry entry = jar.getJarEntry("entry.json");
      try (InputStream data = jar.getInputStream(entry)) {
        if (data.readNBytes(MAX_ENTRY_BYTES + 1).length > MAX_ENTRY_BYTES) {
          throw new IOException("entry.json exceeds the maximum entry size");
        }
      }
      CodeSigner[] signers = entry.getCodeSigners();
      if (signers == null
          || signers.length != 1
          || !certificate.equals(signers[0].getSignerCertPath().getCertificates().get(0))) {
        throw new SecurityException("entry.json was not signed by the repository certificate");
      }
    }
  }

  /** Identifies the key algorithm to JarSigner without carrying any key material. */
  private static final class TransitPrivateKey implements PrivateKey {
    @Override
    public String getAlgorithm() {
      return "RSA";
    }

    @Override
    public String getFormat() {
      return null;
    }

    @Override
    public byte[] getEncoded() {
      return null;
    }
  }

  /** Exposes Transit-backed RSA SHA-256 signing to JarSigner. */
  private static final class TransitProvider extends Provider {
    TransitProvider(String vault, String path, X509Certificate certificate) {
      super("VaultTransit", "1.0", "F-Droid repository signing through Vault Transit");
      putService(
          new Service(
              this, "Signature", "SHA256withRSA", TransitSignature.class.getName(), null, null) {
            @Override
            public Object newInstance(Object parameter) {
              return new TransitSignature(new TransitSigner(vault, path), certificate);
            }
          });
    }
  }

  /** Sends a digest to Vault and checks the returned signature against the public certificate. */
  private static final class TransitSignature extends SignatureSpi {
    private final TransitSigner signer;
    private final X509Certificate certificate;
    private MessageDigest digest;
    private Signature verifier;

    TransitSignature(TransitSigner signer, X509Certificate certificate) {
      this.signer = signer;
      this.certificate = certificate;
    }

    @Override
    protected void engineInitSign(PrivateKey key) throws InvalidKeyException {
      if (!(key instanceof TransitPrivateKey)) {
        throw new InvalidKeyException("expected a Transit key reference");
      }
      try {
        digest = MessageDigest.getInstance("SHA-256");
        verifier = Signature.getInstance("SHA256withRSA");
        verifier.initVerify(certificate);
      } catch (GeneralSecurityException error) {
        throw new InvalidKeyException("initialize repository signature", error);
      }
    }

    @Override
    protected void engineUpdate(byte value) throws SignatureException {
      digest.update(value);
      verifier.update(value);
    }

    @Override
    protected void engineUpdate(byte[] data, int offset, int length) throws SignatureException {
      digest.update(data, offset, length);
      verifier.update(data, offset, length);
    }

    @Override
    protected byte[] engineSign() throws SignatureException {
      byte[] signature = signer.signDigest("sha2-256", digest.digest());
      if (!verifier.verify(signature)) {
        throw new SignatureException("Transit key does not match the repository certificate");
      }
      return signature;
    }

    @Override
    protected void engineInitVerify(PublicKey key) throws InvalidKeyException {
      throw new InvalidKeyException("use the JDK provider for signature verification");
    }

    @Override
    protected boolean engineVerify(byte[] signature) {
      throw new UnsupportedOperationException();
    }

    @Override
    @SuppressWarnings("deprecation")
    protected Object engineGetParameter(String parameter) {
      throw new UnsupportedOperationException();
    }

    @Override
    @SuppressWarnings("deprecation")
    protected void engineSetParameter(String parameter, Object value) {
      throw new UnsupportedOperationException();
    }
  }
}

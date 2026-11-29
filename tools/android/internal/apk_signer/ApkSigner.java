package alwaldend.android;

import com.android.apksig.ApkVerifier;
import com.android.apksig.KeyConfig;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.security.SignatureException;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.util.List;

/** Signs an APK with its existing certificate and a private key held in Vault. */
public final class ApkSigner {
  private ApkSigner() {}

  public static void main(String[] args) throws Exception {
    if (args.length != 4) {
      throw new IllegalArgumentException("expected CERTIFICATE SIGN_PATH INPUT_APK OUTPUT_APK");
    }
    X509Certificate certificate;
    try (InputStream input = Files.newInputStream(Path.of(args[0]))) {
      certificate =
          (X509Certificate) CertificateFactory.getInstance("X.509").generateCertificate(input);
    }
    var key = new KeyConfig.Kms("vault-transit", args[1]);
    var config =
        new com.android.apksig.ApkSigner.SignerConfig.Builder("release", key, List.of(certificate))
            .build();

    Path output = Path.of(args[3]).toAbsolutePath();
    Path work = Files.createTempDirectory(output.getParent(), ".apk-sign-");
    Path candidate = work.resolve(output.getFileName());
    Path signature = work.resolve(output.getFileName() + ".idsig");
    try {
      new com.android.apksig.ApkSigner.Builder(List.of(config))
          .setInputApk(Path.of(args[2]).toFile())
          .setOutputApk(candidate.toFile())
          .setV4SignatureOutputFile(signature.toFile())
          .build()
          .sign();
      var result = new ApkVerifier.Builder(candidate.toFile()).build().verify();
      if (!result.isVerified() || !result.getSignerCertificates().equals(List.of(certificate))) {
        throw new SignatureException("the signed APK did not verify with the app certificate");
      }
      Files.move(
          candidate, output, StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING);
      if (Files.exists(signature)) {
        Files.move(
            signature,
            output.resolveSibling(signature.getFileName()),
            StandardCopyOption.ATOMIC_MOVE,
            StandardCopyOption.REPLACE_EXISTING);
      }
    } finally {
      Files.deleteIfExists(candidate);
      Files.deleteIfExists(signature);
      Files.delete(work);
    }
  }
}

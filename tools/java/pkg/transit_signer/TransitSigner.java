package alwaldend.signing;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.SignatureException;
import java.util.Base64;

/** Signs prehashed RSA digests using the configured Vault Transit key. */
public final class TransitSigner {
  private static final int MAX_SIGNATURE_BYTES = 4096;
  private final String vault;
  private final String path;

  public TransitSigner(String vault, String path) {
    this.vault = vault;
    this.path = path;
  }

  /** Returns the raw PKCS#1 signature for a digest with the named Vault hash algorithm. */
  public byte[] signDigest(String hash, byte[] digest) throws SignatureException {
    String input = Base64.getEncoder().encodeToString(digest);
    try {
      Process request =
          new ProcessBuilder(
                  vault,
                  "write",
                  "-field=signature",
                  path + "/" + hash,
                  "prehashed=true",
                  "signature_algorithm=pkcs1v15",
                  "input=" + input)
              .redirectError(ProcessBuilder.Redirect.INHERIT)
              .start();
      byte[] response;
      try (InputStream stream = request.getInputStream()) {
        response = stream.readNBytes(MAX_SIGNATURE_BYTES + 1);
        if (response.length > MAX_SIGNATURE_BYTES || request.waitFor() != 0) {
          throw new SignatureException("Vault did not return a Transit signature");
        }
      } finally {
        request.destroyForcibly();
      }
      String signature = new String(response, StandardCharsets.US_ASCII).strip();
      if (!signature.matches("vault:v[1-9][0-9]*:[A-Za-z0-9+/]+={0,2}")) {
        throw new SignatureException("Vault returned an invalid signature envelope");
      }
      return Base64.getDecoder().decode(signature.substring(signature.lastIndexOf(':') + 1));
    } catch (InterruptedException error) {
      Thread.currentThread().interrupt();
      throw new SignatureException("interrupted while requesting the Transit signature", error);
    } catch (IOException | IllegalArgumentException error) {
      throw new SignatureException("read Transit signature from Vault", error);
    }
  }
}

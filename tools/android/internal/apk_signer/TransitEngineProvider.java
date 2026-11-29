package alwaldend.android;

import alwaldend.signing.TransitSigner;
import com.android.apksig.KeyConfig;
import com.android.apksig.SignerEngine;
import com.android.apksig.kms.KmsSignerEngineProvider;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.security.spec.AlgorithmParameterSpec;

/** Connects the Android APK signing engine to a Vault Transit key. */
public final class TransitEngineProvider implements KmsSignerEngineProvider {
  @Override
  public String getKmsType() {
    return "vault-transit";
  }

  @Override
  public SignerEngine getInstance(
      KeyConfig.Kms key, String algorithm, AlgorithmParameterSpec parameters) {
    TransitSigner signer =
        new TransitSigner(System.getenv("ANDROID_APK_VAULT_COMMAND"), key.keyAlias);
    return data -> {
      if (parameters != null) {
        throw new NoSuchAlgorithmException("Unsupported APK signature parameters for " + algorithm);
      }
      return switch (algorithm) {
        case "SHA256withRSA" -> signer.signDigest(
            "sha2-256", MessageDigest.getInstance("SHA-256").digest(data));
        case "SHA512withRSA" -> signer.signDigest(
            "sha2-512", MessageDigest.getInstance("SHA-512").digest(data));
        default -> throw new NoSuchAlgorithmException(
            "Unsupported APK signature algorithm " + algorithm);
      };
    };
  }
}

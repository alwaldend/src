"""App-owned APK signing targets backed by Vault Transit."""

load("//projects/al:defs.bzl", "al_binary_run", "al_config", "al_inject", "al_vault_auth")

def android_apk_signing(approle):
    """Declare APK signing for the caller's existing app certificate."""
    al_vault_auth(
        name = "_apk_auth",
        approle = approle,
        extends = "//tools/al:auth",
    )
    al_inject(
        name = "_apk_certificate",
        labels = {"android": "sign-apk"},
        res_env = {
            "ANDROID_APK_CERTIFICATE": {
                "deps": ["certificate_file"],
                "value": "{{ index .Last.Files 0 }}",
            },
        },
        res_file = {
            "certificate_file": {
                "deps": ["apk_certificate"],
                "value": "{{ .Last.Data.certificate }}",
            },
        },
        res_kv = {
            "apk_certificate": {
                "mount": "secrets",
                "path": "alwaldend.com/vault1/approles/{}/apk_signing_certificate".format(approle),
            },
        },
    )
    al_config(
        name = "_apk_config",
        configs = [":_apk_auth", ":_apk_certificate", "//tools/al:config"],
    )
    al_binary_run(
        name = "sign_apk",
        args = [
            "$(rootpath //tools/android/cmd/sign_apk)",
            "--java=$(rootpath //tools/java:java)",
            "--signer=$(rootpath //tools/android/internal/apk_signer:apk_signer_deploy.jar)",
            "--vault=$(rootpath //tools/vault)",
            "--transit-path=transit/default/sign/" + approle,
        ],
        configs = [":_apk_config"],
        data = [
            "//tools/android/cmd/sign_apk",
            "//tools/android/internal/apk_signer:apk_signer_deploy.jar",
            "//tools/java:java",
            "//tools/vault",
        ],
        plugin_labels = {
            "android": "sign-apk",
            "vault_env": "default_default",
        },
    )

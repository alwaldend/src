"""App-owned APK signing targets backed by the app's Vault AppRole."""

load("@bazel_skylib//lib:shell.bzl", "shell")
load("//projects/al:defs.bzl", "al_binary_run", "al_config", "al_inject", "al_vault_auth")

def android_apk_signing(approle, certificate_subject):
    """Declare initialization and signing for the caller's existing app key."""
    path = "alwaldend.com/vault1/approles/{}/apk_signing".format(approle)
    al_vault_auth(
        name = "_apk_auth",
        approle = approle,
        extends = "//tools/al:auth",
    )
    al_inject(
        name = "_apk_key",
        labels = {"android": "sign-apk"},
        res_env = {
            "ANDROID_APK_KEYSTORE": {
                "deps": ["apk_keystore"],
                "value": "{{ index .Last.Files 0 }}",
            },
            "ANDROID_APK_KEY_PASSWORD": {
                "deps": ["apk_signing"],
                "value": "{{ .Last.Data.password }}",
            },
        },
        res_file = {
            "apk_keystore": {
                "deps": ["apk_signing"],
                "value": "{{ b64decode .Last.Data.keystore_base64 }}",
            },
        },
        res_kv = {
            "apk_signing": {
                "mount": "secrets",
                "path": path,
            },
        },
    )
    al_config(
        name = "_apk_config",
        configs = [":_apk_auth", ":_apk_key", "//tools/al:config"],
    )
    al_binary_run(
        name = "initialize_apk_key",
        args = [
            "$(rootpath //tools/fdroid/cmd/initialize_key)",
            "--keytool=$(rootpath //tools/java:keytool)",
            "--vault=$(rootpath //tools/vault)",
            "--vault-mount=secrets",
            "--secret-path=" + path,
            "--key-alias=release",
            shell.quote("--certificate-subject=" + certificate_subject),
        ],
        configs = [":_apk_config"],
        data = [
            "//tools/fdroid/cmd/initialize_key",
            "//tools/java:keytool",
            "//tools/vault",
        ],
        plugin_labels = {"vault_env": "default_default"},
    )
    al_binary_run(
        name = "sign_apk",
        args = [
            "$(rootpath //tools/android/cmd/sign_apk)",
            "--apksigner=$(rootpath @androidsdk//:apksigner)",
        ],
        configs = [":_apk_config"],
        data = [
            "//tools/android/cmd/sign_apk",
            "@androidsdk//:apksigner",
        ],
        plugin_labels = {"android": "sign-apk"},
    )

package graphenebook_test

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"testing"
)

// TestZenbookFirmware checks the Linux paths and bytes against the verified ASUS BSP.
func TestZenbookFirmware(t *testing.T) {
	if flag.NArg() != 1 {
		t.Fatal("expected a firmware directory")
	}
	want := map[string]string{
		"ath12k/QCC2072/hw1.0/board.bin":              "eeb1311ec3e4955323f1b62247d4caeaad1f292938e2077dfdc466d6a4d3be86",
		"qca/hmtbtfw20.tlv":                           "7ee3f2b968d0616b67676a67e7c7e9de1e3fd0e4d4f96c5cc364650280563ad5",
		"qca/hmtnv20.b105":                            "57c3cf985ff407606db950574daf639ca9f279bdd37675acccd7ad1d980761ef",
		"qca/hmtnv20.b107":                            "57c3cf985ff407606db950574daf639ca9f279bdd37675acccd7ad1d980761ef",
		"qca/hmtnv20.b108":                            "57c3cf985ff407606db950574daf639ca9f279bdd37675acccd7ad1d980761ef",
		"qca/hmtnv20.b10f":                            "3af0e8c65c3f119a2380820a24af4979d5affc2751a22170ecd9f318e25e77ff",
		"qca/hmtnv20.b112":                            "6cc9e4609bde5cba32460ecd691ed39bcf2de14d6ae59e501c9c9fc637c54b4b",
		"qca/hmtnv20.b3b":                             "f0b2bd0050d1b8d935c9fad533352a9fbccccb47fafbd191d2044a8caacc4b7c",
		"qca/hmtnv20.bin":                             "f0b2bd0050d1b8d935c9fad533352a9fbccccb47fafbd191d2044a8caacc4b7c",
		"qcom/glymur/ASUSTeK/UX3407NA/adsp_dtbs.elf":  "7906466c734b2f360d48cf086f80b6e04d84e9b02255c74545aa28d5df1e932c",
		"qcom/glymur/ASUSTeK/UX3407NA/cdsp_dtbs.elf":  "9bee104a48d4aac647287d6c1454df170c1cff7158a2352711fd1e2163ea6d1d",
		"qcom/glymur/ASUSTeK/UX3407NA/qcadsp8480.mbn": "67b4e129d4d60fccd05d85be3754168f46535549a03a3627c598d634e73df49d",
		"qcom/glymur/ASUSTeK/UX3407NA/qccdsp8480.mbn": "acf13d29288d283793f418a36650e8a261eed927d30de109a59cb2210f458794",
		"qcom/glymur/ASUSTeK/UX3407NA/qcvss8480.mbn":  "cb696e6dd56a7e5ec2d1b09295c26ac5b6c239f63c6114a66a5839d89d3b1fd1",
	}
	root := os.DirFS(flag.Arg(0))
	err := fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk firmware path %q: %w", path, err)
		}
		if entry.IsDir() {
			return nil
		}
		hash, ok := want[path]
		if !ok {
			t.Errorf("unexpected firmware file %q", path)
			return nil
		}
		delete(want, path)
		data, err := fs.ReadFile(root, path)
		if err != nil {
			return fmt.Errorf("read firmware file %q: %w", path, err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != hash {
			t.Errorf("%s SHA-256 = %s, want %s", path, got, hash)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path := range want {
		t.Errorf("missing firmware file %q", path)
	}
}

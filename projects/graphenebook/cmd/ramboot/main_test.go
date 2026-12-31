package main

import (
	"slices"
	"testing"
)

// TestAttachPartitions checks that the fstab controls loop assignment even
// when image and mount ordering differ. RAM filesystems have no backing image.
func TestAttachPartitions(t *testing.T) {
	const table = "# board mounts\n/dev/block/loop1 /vendor ext4 ro wait,first_stage_mount\n" +
		"tmpfs /metadata tmpfs nosuid first_stage_mount\n" +
		"/dev/block/loop0 /system erofs ro wait,first_stage_mount\n" +
		"/dev/block/loop5 /system_dlkm erofs ro wait,first_stage_mount\n"
	var got []string
	err := attachPartitions(table, func(image, device string) error {
		got = append(got, image+" "+device)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/vendor.img /dev/loop1", "/system.img /dev/loop0", "/system_dlkm.img /dev/loop5"}
	if !slices.Equal(got, want) {
		t.Fatalf("attached %v, want %v", got, want)
	}
}

// TestRejectOtherMounts prevents a board configuration from using internal storage.
func TestRejectOtherMounts(t *testing.T) {
	for _, table := range []string{
		"/dev/block/nvme0n1 /system erofs ro wait,first_stage_mount",
		"/dev/block/loop0 /../vendor erofs ro wait,first_stage_mount",
		"/dev/block/loop../../nvme0n1 /system erofs ro wait,first_stage_mount",
		"/dev/block/loop0",
	} {
		err := attachPartitions(table, func(image, device string) error {
			t.Fatalf("attempted %s on %s", image, device)
			return nil
		})
		if err == nil {
			t.Fatalf("accepted %q", table)
		}
	}
}

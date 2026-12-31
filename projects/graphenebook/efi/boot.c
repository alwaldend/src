// Q35 only. GBL boots Linux without the EFI configuration table pointer.
// Publish OVMF's ACPI root through the legacy x86 discovery path first.
#include <Uefi.h>

// These EDK II headers require the base types from Uefi.h.
#include <Guid/Acpi.h>
#include <IndustryStandard/Acpi20.h>
#include <Protocol/DevicePathUtilities.h>
#include <Protocol/LoadedImage.h>

typedef EFI_ACPI_2_0_ROOT_SYSTEM_DESCRIPTION_POINTER RSDP;

#define GBL_PATH L"\\EFI\\BOOT\\GBL.EFI"

static BOOLEAN valid_sum(const void* data, UINTN size) {
    const UINT8* bytes = data;
    UINT8 sum = 0;
    for (UINTN i = 0; i < size; ++i) {
        sum += bytes[i];
    }
    return sum == 0;
}

static RSDP* acpi_root(EFI_SYSTEM_TABLE* system) {
    const EFI_GUID acpi = EFI_ACPI_TABLE_GUID;
    for (UINTN i = 0; i < system->NumberOfTableEntries; ++i) {
        EFI_CONFIGURATION_TABLE* table = &system->ConfigurationTable[i];
        const UINT8* guid = (const UINT8*)&table->VendorGuid;
        UINTN j = 0;
        while (j < sizeof(acpi) && guid[j] == ((const UINT8*)&acpi)[j]) {
            ++j;
        }
        if (j != sizeof(acpi)) {
            continue;
        }

        RSDP* root = table->VendorTable;
        if (root &&
            root->Signature ==
                EFI_ACPI_2_0_ROOT_SYSTEM_DESCRIPTION_POINTER_SIGNATURE &&
            root->Revision >= 2 && root->Length == sizeof(*root) &&
            valid_sum(root, OFFSET_OF(RSDP, Length)) &&
            valid_sum(root, sizeof(*root))) {
            return root;
        }
    }
    return NULL;
}

// Load GBL from this ESP so its image handle identifies the NVMe disk.
static EFI_STATUS load_gbl(EFI_BOOT_SERVICES* bs, EFI_HANDLE image,
                           EFI_HANDLE* child) {
    EFI_GUID loaded_guid = EFI_LOADED_IMAGE_PROTOCOL_GUID;
    EFI_GUID path_guid = EFI_DEVICE_PATH_PROTOCOL_GUID;
    EFI_GUID utils_guid = EFI_DEVICE_PATH_UTILITIES_PROTOCOL_GUID;
    EFI_LOADED_IMAGE_PROTOCOL* loaded;
    EFI_DEVICE_PATH_PROTOCOL* volume;
    EFI_DEVICE_PATH_UTILITIES_PROTOCOL* utils;
    EFI_STATUS status =
        bs->HandleProtocol(image, &loaded_guid, (VOID**)&loaded);
    if (EFI_ERROR(status)) {
        return status;
    }
    status =
        bs->HandleProtocol(loaded->DeviceHandle, &path_guid, (VOID**)&volume);
    if (EFI_ERROR(status)) {
        return status;
    }
    status = bs->LocateProtocol(&utils_guid, NULL, (VOID**)&utils);
    if (EFI_ERROR(status)) {
        return status;
    }

    static struct {
        EFI_DEVICE_PATH_PROTOCOL header;
        CHAR16 path[sizeof(GBL_PATH) / sizeof(CHAR16)];
    } file = {{MEDIA_DEVICE_PATH, MEDIA_FILEPATH_DP, {sizeof(file), 0}},
              GBL_PATH};
    EFI_DEVICE_PATH_PROTOCOL* path =
        utils->AppendDeviceNode(volume, &file.header);
    if (!path) {
        return EFI_OUT_OF_RESOURCES;
    }
    status = bs->LoadImage(FALSE, image, path, NULL, 0, child);
    bs->FreePool(path);
    return status;
}

EFI_STATUS EFIAPI efi_main(EFI_HANDLE image, EFI_SYSTEM_TABLE* system) {
    EFI_BOOT_SERVICES* bs = system->BootServices;
    EFI_HANDLE child;
    EFI_STATUS status = load_gbl(bs, image, &child);
    if (EFI_ERROR(status)) {
        system->ConOut->OutputString(system->ConOut,
                                     L"GrapheneBook: cannot load GBL.EFI\r\n");
        return status;
    }

    // The BIOS data area holds the EBDA segment at 0040:000e. Leave an
    // existing EBDA alone. ACPI scans its first KiB on 16-byte boundaries.
    volatile UINT16* segment = (volatile UINT16*)0x40e;
    if (*segment) {
        return bs->StartImage(child, NULL, NULL);
    }

    RSDP* root = acpi_root(system);
    EFI_PHYSICAL_ADDRESS page = 0x9ffff;  // Last byte below the VGA aperture.
    status = root ? bs->AllocatePages(AllocateMaxAddress, EfiACPIReclaimMemory,
                                      1, &page)
                  : EFI_NOT_FOUND;
    if (!EFI_ERROR(status) && page == 0) {
        bs->FreePages(page, 1);
        status = EFI_OUT_OF_RESOURCES;
    }
    if (EFI_ERROR(status)) {
        system->ConOut->OutputString(system->ConOut,
                                     L"GrapheneBook: ACPI handoff failed\r\n");
        bs->UnloadImage(child);
        return status;
    }

    UINT8* ebda = (UINT8*)(UINTN)page;
    bs->SetMem(ebda, EFI_PAGE_SIZE, 0);
    ebda[0] = EFI_PAGE_SIZE / 1024;
    bs->CopyMem(ebda + 16, root, sizeof(*root));
    *segment = (UINT16)(page >> 4);
    status = bs->StartImage(child, NULL, NULL);
    *segment = 0;
    bs->FreePages(page, 1);
    return status;
}

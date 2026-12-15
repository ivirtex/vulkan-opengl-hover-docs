[**VkExternalMemoryHandleTypeFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) — Bitmask specifying external memory handle types

Possible values of [VkImportMemoryWin32HandleInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryWin32HandleInfoNV.html)::`handleType`, specifying the type of an external memory handle, are:

```c
// Provided by VK_NV_external_memory_capabilities
typedef enum VkExternalMemoryHandleTypeFlagBitsNV {
    VK_EXTERNAL_MEMORY_HANDLE_TYPE_OPAQUE_WIN32_BIT_NV = 0x00000001,
    VK_EXTERNAL_MEMORY_HANDLE_TYPE_OPAQUE_WIN32_KMT_BIT_NV = 0x00000002,
    VK_EXTERNAL_MEMORY_HANDLE_TYPE_D3D11_IMAGE_BIT_NV = 0x00000004,
    VK_EXTERNAL_MEMORY_HANDLE_TYPE_D3D11_IMAGE_KMT_BIT_NV = 0x00000008,
} VkExternalMemoryHandleTypeFlagBitsNV;
```

## Description

- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_OPAQUE\_WIN32\_KMT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) specifies a handle to memory returned by [vkGetMemoryWin32HandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryWin32HandleNV.html).
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) specifies a handle to memory returned by [vkGetMemoryWin32HandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryWin32HandleNV.html), or one duplicated from such a handle using `DuplicateHandle()`.
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_D3D11\_IMAGE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) specifies a valid NT handle to memory returned by `IDXGIResource1::CreateSharedHandle`, or a handle duplicated from such a handle using `DuplicateHandle()`.
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_D3D11\_IMAGE\_KMT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) specifies a handle to memory returned by `IDXGIResource::GetSharedHandle()`.

## See Also

[VK\_NV\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory_capabilities.html), [VkExternalMemoryHandleTypeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagsNV.html)

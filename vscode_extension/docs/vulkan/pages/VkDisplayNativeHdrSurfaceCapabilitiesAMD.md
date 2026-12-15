[**VkDisplayNativeHdrSurfaceCapabilitiesAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayNativeHdrSurfaceCapabilitiesAMD.html) — Structure describing display native HDR specific capabilities of a surface

The `VkDisplayNativeHdrSurfaceCapabilitiesAMD` structure is defined as:

```c
// Provided by VK_AMD_display_native_hdr
typedef struct VkDisplayNativeHdrSurfaceCapabilitiesAMD {
    VkStructureType sType;
    void* pNext;
    VkBool32 localDimmingSupport;
} VkDisplayNativeHdrSurfaceCapabilitiesAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `localDimmingSupport` specifies whether the surface supports local dimming. If this is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), [VkSwapchainDisplayNativeHdrCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainDisplayNativeHdrCreateInfoAMD.html) **can** be used to explicitly enable or disable local dimming for the surface. Local dimming may also be overridden by [vkSetLocalDimmingAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLocalDimmingAMD.html) during the lifetime of the swapchain.

## See Also

[VK\_AMD\_display\_native\_hdr](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_display_native_hdr.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

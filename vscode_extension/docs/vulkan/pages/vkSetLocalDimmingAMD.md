[**vkSetLocalDimmingAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLocalDimmingAMD.html) — Set Local Dimming

The local dimming HDR setting may also be changed over the life of a swapchain by calling:

```c
// Provided by VK_AMD_display_native_hdr
void vkSetLocalDimmingAMD(
    VkDevice device,
    VkSwapchainKHR swapChain,
    VkBool32 localDimmingEnable);
```

## Parameters

- `device` is the device associated with `swapChain`.
- `swapChain` handle to enable local dimming.
- `localDimmingEnable` specifies whether local dimming is enabled for the swapchain.

### Valid Usage

- [VkDisplayNativeHdrSurfaceCapabilitiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayNativeHdrSurfaceCapabilitiesAMD.html)::`localDimmingSupport` **must** be supported

## See Also

[VK\_AMD\_display\_native\_hdr](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_display_native_hdr.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)

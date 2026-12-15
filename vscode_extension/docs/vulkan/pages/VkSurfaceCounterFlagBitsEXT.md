[**VkSurfaceCounterFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html) — Surface-relative counter types

Bits which **can** be set in [VkSurfaceCapabilities2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2EXT.html)::`supportedSurfaceCounters`, indicating supported surface counter types, are:

```c
// Provided by VK_EXT_display_surface_counter
typedef enum VkSurfaceCounterFlagBitsEXT {
    VK_SURFACE_COUNTER_VBLANK_BIT_EXT = 0x00000001,
  // VK_SURFACE_COUNTER_VBLANK_EXT is a legacy alias
    VK_SURFACE_COUNTER_VBLANK_EXT = VK_SURFACE_COUNTER_VBLANK_BIT_EXT,
} VkSurfaceCounterFlagBitsEXT;
```

## Description

- [VK\_SURFACE\_COUNTER\_VBLANK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html) specifies a counter incrementing once every time a vertical blanking period occurs on the display associated with the surface.

## See Also

[VK\_EXT\_display\_surface\_counter](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_surface_counter.html), [VkSurfaceCounterFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagsEXT.html), [vkGetSwapchainCounterEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainCounterEXT.html)

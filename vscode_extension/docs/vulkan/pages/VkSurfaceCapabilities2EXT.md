[**VkSurfaceCapabilities2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2EXT.html) — Structure describing capabilities of a surface

The `VkSurfaceCapabilities2EXT` structure is defined as:

```c
// Provided by VK_EXT_display_surface_counter
typedef struct VkSurfaceCapabilities2EXT {
    VkStructureType sType;
    void* pNext;
    uint32_t minImageCount;
    uint32_t maxImageCount;
    VkExtent2D currentExtent;
    VkExtent2D minImageExtent;
    VkExtent2D maxImageExtent;
    uint32_t maxImageArrayLayers;
    VkSurfaceTransformFlagsKHR supportedTransforms;
    VkSurfaceTransformFlagBitsKHR currentTransform;
    VkCompositeAlphaFlagsKHR supportedCompositeAlpha;
    VkImageUsageFlags supportedUsageFlags;
    VkSurfaceCounterFlagsEXT supportedSurfaceCounters;
} VkSurfaceCapabilities2EXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `minImageCount` is the minimum number of images the specified device supports for a swapchain created for the surface, and will be at least one.
- `maxImageCount` is the maximum number of images the specified device supports for a swapchain created for the surface, and will be either 0, or greater than or equal to `minImageCount`. A value of 0 means that there is no limit on the number of images, though there **may** be limits related to the total amount of memory used by presentable images.
- `currentExtent` is the current width and height of the surface, or the special value (0xFFFFFFFF, 0xFFFFFFFF) indicating that the surface size will be determined by the extent of a swapchain targeting the surface.
- `minImageExtent` contains the smallest valid swapchain extent for the surface on the specified device. The `width` and `height` of the extent will each be less than or equal to the corresponding `width` and `height` of `currentExtent`, unless `currentExtent` has the special value described above.
- `maxImageExtent` contains the largest valid swapchain extent for the surface on the specified device. The `width` and `height` of the extent will each be greater than or equal to the corresponding `width` and `height` of `minImageExtent`. The `width` and `height` of the extent will each be greater than or equal to the corresponding `width` and `height` of `currentExtent`, unless `currentExtent` has the special value described above.
- `maxImageArrayLayers` is the maximum number of layers presentable images **can** have for a swapchain created for this device and surface, and will be at least one.
- `supportedTransforms` is a bitmask of [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html) indicating the presentation transforms supported for the surface on the specified device. At least one bit will be set.
- `currentTransform` is a [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html) value indicating the surface’s current transform relative to the presentation engine’s natural orientation.
- `supportedCompositeAlpha` is a bitmask of [VkCompositeAlphaFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompositeAlphaFlagBitsKHR.html), representing the alpha compositing modes supported by the presentation engine for the surface on the specified device, and at least one bit will be set. Opaque composition **can** be achieved in any alpha compositing mode by either using an image format that has no alpha component, or by ensuring that all pixels in the presentable images have an alpha value of 1.0.
- `supportedUsageFlags` is a bitmask of [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) representing the ways the application **can** use the presentable images of a swapchain created with [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) set to [VK\_PRESENT\_MODE\_FIFO\_LATEST\_READY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), [VK\_PRESENT\_MODE\_IMMEDIATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), [VK\_PRESENT\_MODE\_MAILBOX\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), [VK\_PRESENT\_MODE\_FIFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) or [VK\_PRESENT\_MODE\_FIFO\_RELAXED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) for the surface on the specified device. [VK\_IMAGE\_USAGE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) **must** be included in the set. Implementations **may** support additional usages.
- `supportedSurfaceCounters` is a bitmask of [VkSurfaceCounterFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html) indicating the supported surface counter types. It **must** not include [VK\_SURFACE\_COUNTER\_VBLANK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html) unless the surface queried is a [display surface](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#wsi-display-surfaces).

## See Also

[VK\_EXT\_display\_surface\_counter](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_surface_counter.html), [VkCompositeAlphaFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompositeAlphaFlagsKHR.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSurfaceCounterFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagsEXT.html), [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), [VkSurfaceTransformFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagsKHR.html), [vkGetPhysicalDeviceSurfaceCapabilities2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2EXT.html)

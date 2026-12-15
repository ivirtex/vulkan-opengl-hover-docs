[**VkDisplayPlaneAlphaFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html) — Alpha blending type

Bits which **can** be set in [VkDisplaySurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceCreateInfoKHR.html)::`alphaMode`, specifying the type of alpha blending to use on a display, are:

```c
// Provided by VK_KHR_display
typedef enum VkDisplayPlaneAlphaFlagBitsKHR {
    VK_DISPLAY_PLANE_ALPHA_OPAQUE_BIT_KHR = 0x00000001,
    VK_DISPLAY_PLANE_ALPHA_GLOBAL_BIT_KHR = 0x00000002,
    VK_DISPLAY_PLANE_ALPHA_PER_PIXEL_BIT_KHR = 0x00000004,
    VK_DISPLAY_PLANE_ALPHA_PER_PIXEL_PREMULTIPLIED_BIT_KHR = 0x00000008,
} VkDisplayPlaneAlphaFlagBitsKHR;
```

## Description

- [VK\_DISPLAY\_PLANE\_ALPHA\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html) specifies that the source image will be treated as opaque.
- [VK\_DISPLAY\_PLANE\_ALPHA\_GLOBAL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html) specifies that a global alpha value **must** be specified that will be applied to all pixels in the source image.
- [VK\_DISPLAY\_PLANE\_ALPHA\_PER\_PIXEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html) specifies that the alpha value will be determined by the alpha component of the source image’s pixels. If the source format contains no alpha values, no blending will be applied. The source alpha values are not premultiplied into the source image’s other color components.
- [VK\_DISPLAY\_PLANE\_ALPHA\_PER\_PIXEL\_PREMULTIPLIED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html) is equivalent to [VK\_DISPLAY\_PLANE\_ALPHA\_PER\_PIXEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html), except the source alpha values are assumed to be premultiplied into the source image’s other color components.

## See Also

[VK\_KHR\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_display.html), [VkDisplayPlaneAlphaFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagsKHR.html), [VkDisplaySurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceCreateInfoKHR.html)

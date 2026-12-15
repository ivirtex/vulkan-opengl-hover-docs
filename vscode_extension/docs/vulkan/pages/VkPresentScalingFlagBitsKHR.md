[**VkPresentScalingFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagBitsKHR.html) — Bitmask specifying presentation scaling methods

Bits which **may** be set in [VkSurfacePresentScalingCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html)::`supportedPresentScaling`, specifying scaling modes supported by the surface, are:

```c
// Provided by VK_KHR_surface_maintenance1
typedef enum VkPresentScalingFlagBitsKHR {
    VK_PRESENT_SCALING_ONE_TO_ONE_BIT_KHR = 0x00000001,
    VK_PRESENT_SCALING_ASPECT_RATIO_STRETCH_BIT_KHR = 0x00000002,
    VK_PRESENT_SCALING_STRETCH_BIT_KHR = 0x00000004,
    VK_PRESENT_SCALING_ONE_TO_ONE_BIT_EXT = VK_PRESENT_SCALING_ONE_TO_ONE_BIT_KHR,
    VK_PRESENT_SCALING_ASPECT_RATIO_STRETCH_BIT_EXT = VK_PRESENT_SCALING_ASPECT_RATIO_STRETCH_BIT_KHR,
    VK_PRESENT_SCALING_STRETCH_BIT_EXT = VK_PRESENT_SCALING_STRETCH_BIT_KHR,
} VkPresentScalingFlagBitsKHR;
```

```c
// Provided by VK_EXT_surface_maintenance1
// Equivalent to VkPresentScalingFlagBitsKHR
typedef VkPresentScalingFlagBitsKHR VkPresentScalingFlagBitsEXT;
```

## Description

- [VK\_PRESENT\_SCALING\_ONE\_TO\_ONE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagBitsEXT.html) specifies that no scaling occurs, and pixels in the swapchain image are mapped to one and only one pixel in the surface. The mapping between pixels is defined by the chosen presentation gravity.
- [VK\_PRESENT\_SCALING\_ASPECT\_RATIO\_STRETCH\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagBitsEXT.html) specifies that the swapchain image will be minified or magnified such that at least one of the resulting width or height is equal to the corresponding surface dimension, and the other resulting dimension is less than or equal to the corresponding surface dimension, with the aspect ratio of the resulting image being identical to that of the original swapchain image.
- [VK\_PRESENT\_SCALING\_STRETCH\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagBitsEXT.html) specifies that the swapchain image will be minified or magnified such that the resulting image dimensions are equal to those of the surface.

## See Also

[VK\_EXT\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_surface_maintenance1.html), [VK\_KHR\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface_maintenance1.html), [VkPresentScalingFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagsKHR.html)

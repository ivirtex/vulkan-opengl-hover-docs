[**VkPresentGravityFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsKHR.html) — Bitmask specifying presentation pixel gravity on either the x or y axis

Bits which **may** be set in the [VkSurfacePresentScalingCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html)::`supportedPresentGravityX` or `supportedPresentGravityY` fields, specifying the gravity of presented pixels supported by the surface, are:

```c
// Provided by VK_KHR_surface_maintenance1
typedef enum VkPresentGravityFlagBitsKHR {
    VK_PRESENT_GRAVITY_MIN_BIT_KHR = 0x00000001,
    VK_PRESENT_GRAVITY_MAX_BIT_KHR = 0x00000002,
    VK_PRESENT_GRAVITY_CENTERED_BIT_KHR = 0x00000004,
    VK_PRESENT_GRAVITY_MIN_BIT_EXT = VK_PRESENT_GRAVITY_MIN_BIT_KHR,
    VK_PRESENT_GRAVITY_MAX_BIT_EXT = VK_PRESENT_GRAVITY_MAX_BIT_KHR,
    VK_PRESENT_GRAVITY_CENTERED_BIT_EXT = VK_PRESENT_GRAVITY_CENTERED_BIT_KHR,
} VkPresentGravityFlagBitsKHR;
```

```c
// Provided by VK_EXT_surface_maintenance1
// Equivalent to VkPresentGravityFlagBitsKHR
typedef VkPresentGravityFlagBitsKHR VkPresentGravityFlagBitsEXT;
```

## Description

- [VK\_PRESENT\_GRAVITY\_MIN\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsEXT.html) means that the pixels will gravitate towards the top or left side of the surface.
- [VK\_PRESENT\_GRAVITY\_MAX\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsEXT.html) means that the pixels will gravitate towards the bottom or right side of the surface.
- [VK\_PRESENT\_GRAVITY\_CENTERED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsEXT.html) means that the pixels will be centered in the surface.

If the value in [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)::`currentTransform` is not [VK\_SURFACE\_TRANSFORM\_IDENTITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), it is implementation-defined whether the gravity configuration applies to the presented image before or after transformation.

## See Also

[VK\_EXT\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_surface_maintenance1.html), [VK\_KHR\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface_maintenance1.html), [VkPresentGravityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagsKHR.html)

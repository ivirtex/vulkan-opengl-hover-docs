[**VkSurfacePresentScalingCapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html) — Structure describing the presentation scaling capabilities of the surface

The `VkSurfacePresentScalingCapabilitiesKHR` structure is defined as:

```c
// Provided by VK_KHR_surface_maintenance1
typedef struct VkSurfacePresentScalingCapabilitiesKHR {
    VkStructureType sType;
    void* pNext;
    VkPresentScalingFlagsKHR supportedPresentScaling;
    VkPresentGravityFlagsKHR supportedPresentGravityX;
    VkPresentGravityFlagsKHR supportedPresentGravityY;
    VkExtent2D minScaledImageExtent;
    VkExtent2D maxScaledImageExtent;
} VkSurfacePresentScalingCapabilitiesKHR;
```

```c
// Provided by VK_EXT_surface_maintenance1
// Equivalent to VkSurfacePresentScalingCapabilitiesKHR
typedef VkSurfacePresentScalingCapabilitiesKHR VkSurfacePresentScalingCapabilitiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `supportedPresentScaling` is a bitmask of [VkPresentScalingFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagBitsKHR.html) representing the scaling methods supported by the surface, or `0` if application-defined scaling is not supported.
- `supportedPresentGravityX` is a bitmask of [VkPresentGravityFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsKHR.html) representing the X-axis pixel gravity supported by the surface, or `0` if Vulkan-defined pixel gravity is not supported for the X axis.
- `supportedPresentGravityY` is a bitmask of [VkPresentGravityFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsKHR.html) representing the Y-axis pixel gravity supported by the surface, or `0` if Vulkan-defined pixel gravity is not supported for the Y axis.
- `minScaledImageExtent` contains the smallest valid swapchain extent for the surface on the specified device when one of the scaling methods specified in `supportedPresentScaling` is used, or the special value (0xFFFFFFFF, 0xFFFFFFFF) indicating that the surface size will be determined by the extent of a swapchain targeting the surface. The `width` and `height` of the extent will each be less than or equal to the corresponding `width` and `height` of [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)::`minImageExtent`.
- `maxScaledImageExtent` contains the largest valid swapchain extent for the surface on the specified device when one of the scaling methods specified in `supportedPresentScaling` is used, or the special value described above for `minScaledImageExtent`. The `width` and `height` of the extent will each be greater than or equal to the corresponding `width` and `height` of [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)::`maxImageExtent`.

## Description

To query the set of supported scaling modes for a given present mode, add a [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) structure in the `pNext` chain of [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html) when calling [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html). The implementation **must** return the same values in `VkSurfacePresentScalingCapabilitiesKHR` for any of the compatible present modes as obtained through [VkSurfacePresentModeCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeCompatibilityKHR.html).

The application **can** specify the scaling mode when creating a swapchain through the use of [VkSwapchainPresentScalingCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentScalingCreateInfoKHR.html).

## See Also

[VK\_EXT\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_surface_maintenance1.html), [VK\_KHR\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface_maintenance1.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkPresentGravityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagsKHR.html), [VkPresentScalingFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagsKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

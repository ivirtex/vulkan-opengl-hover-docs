[**VkSurfacePresentModeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) — Structure describing present mode of a surface

The `VkSurfacePresentModeKHR` structure is defined as:

```c
// Provided by VK_KHR_surface_maintenance1
typedef struct VkSurfacePresentModeKHR {
    VkStructureType sType;
    void* pNext;
    VkPresentModeKHR presentMode;
} VkSurfacePresentModeKHR;
```

```c
// Provided by VK_EXT_surface_maintenance1
// Equivalent to VkSurfacePresentModeKHR
typedef VkSurfacePresentModeKHR VkSurfacePresentModeEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentMode` is the presentation mode the swapchain will use.

## Description

If the `VkSurfacePresentModeKHR` structure is included in the `pNext` chain of [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html), the values returned in [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)::`minImageCount`, [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)::`maxImageCount`, [VkSurfacePresentScalingCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html)::`minScaledImageExtent`, and [VkSurfacePresentScalingCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html)::`maxScaledImageExtent` are valid only for the specified `presentMode`. If `presentMode` is [VK\_PRESENT\_MODE\_SHARED\_DEMAND\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) or [VK\_PRESENT\_MODE\_SHARED\_CONTINUOUS\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), the per-present mode image counts **must** both be one. The per-present mode image counts **may** be less-than or greater-than the image counts returned when `VkSurfacePresentModeKHR` is not provided.

> If [VkSwapchainPresentModesCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentModesCreateInfoKHR.html) is provided to swapchain creation, the requirements for forward progress may be less strict. For example, a FIFO swapchain might only require 2 images to guarantee forward progress, but a MAILBOX one might require 4. Without the per-present image counts, such an implementation would have to return 4 in [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)::`minImageCount`, which pessimizes FIFO. Conversely, an implementation may return a low number for minImageCount, but internally bump the image count when the application queries [vkGetSwapchainImagesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainImagesKHR.html), which can surprise applications, and is not discoverable until swapchain creation. Using `VkSurfacePresentModeKHR` and [VkSwapchainPresentModesCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentModesCreateInfoKHR.html) together effectively removes this problem.
>
> [VkSwapchainPresentModesCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentModesCreateInfoKHR.html) is required for backwards compatibility with applications that do not know about, or make use of this feature.

### Valid Usage

- `presentMode` **must** be a value reported by [vkGetPhysicalDeviceSurfacePresentModesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfacePresentModesKHR.html) for the specified surface

## See Also

[VK\_EXT\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_surface_maintenance1.html), [VK\_KHR\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface_maintenance1.html), [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

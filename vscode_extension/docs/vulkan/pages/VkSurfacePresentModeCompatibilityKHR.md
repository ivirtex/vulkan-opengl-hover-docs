[**VkSurfacePresentModeCompatibilityKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeCompatibilityKHR.html) — Structure describing the subset of compatible presentation modes for the purposes of switching without swapchain recreation

The `VkSurfacePresentModeCompatibilityKHR` structure is defined as:

```c
// Provided by VK_KHR_surface_maintenance1
typedef struct VkSurfacePresentModeCompatibilityKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t presentModeCount;
    VkPresentModeKHR* pPresentModes;
} VkSurfacePresentModeCompatibilityKHR;
```

```c
// Provided by VK_EXT_surface_maintenance1
// Equivalent to VkSurfacePresentModeCompatibilityKHR
typedef VkSurfacePresentModeCompatibilityKHR VkSurfacePresentModeCompatibilityEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentModeCount` is an integer related to the number of present modes available or queried, as described below.
- `pPresentModes` is a pointer to an array of [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) in which present modes compatible with a given present mode are returned.

## Description

If `pPresentModes` is `NULL`, then the number of present modes that are compatible with the one specified in [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) is returned in `presentModeCount`. Otherwise, `presentModeCount` **must** be set by the application to the number of elements in the `pPresentModes` array, and on return is overwritten with the number of values actually written to `pPresentModes`. If the value of `presentModeCount` is less than the number of compatible present modes that are supported, at most `presentModeCount` values will be written to `pPresentModes`. The implementation **must** include the present mode passed to [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) in `pPresentModes`, unless `presentModeCount` is zero.

To query the set of present modes compatible with a given initial present mode, add a [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) structure in the `pNext` chain of [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html) when calling [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html).

The application **can** create a swapchain whose present mode **can** be modified through the use of [VkSwapchainPresentModesCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentModesCreateInfoKHR.html).

## See Also

[VK\_EXT\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_surface_maintenance1.html), [VK\_KHR\_surface\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface_maintenance1.html), [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

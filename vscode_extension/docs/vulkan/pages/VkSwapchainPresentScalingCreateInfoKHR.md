[**VkSwapchainPresentScalingCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentScalingCreateInfoKHR.html) — Scaling behavior when presenting to the surface

When an application presents a swapchain image with dimensions different than those of the target surface, different behavior is possible on different platforms per their respective specifications:

- Presentation fails and [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned
- Scaling is done and [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) or [VK\_SUBOPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned
- Unspecified scaling using an arbitrary combination of stretching, centering and/or clipping.

Applications **can** define specific behavior when creating a swapchain by including the `VkSwapchainPresentScalingCreateInfoKHR` structure in the `pNext` chain of the [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) structure.

The `VkSwapchainPresentScalingCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_swapchain_maintenance1
typedef struct VkSwapchainPresentScalingCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkPresentScalingFlagsKHR scalingBehavior;
    VkPresentGravityFlagsKHR presentGravityX;
    VkPresentGravityFlagsKHR presentGravityY;
} VkSwapchainPresentScalingCreateInfoKHR;
```

```c
// Provided by VK_EXT_swapchain_maintenance1
// Equivalent to VkSwapchainPresentScalingCreateInfoKHR
typedef VkSwapchainPresentScalingCreateInfoKHR VkSwapchainPresentScalingCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `scalingBehavior` is `0` or the scaling method to use when the dimensions of the surface and swapchain images differ.
- `presentGravityX` is `0` or the x-axis direction in which swapchain image pixels gravitate relative to the surface when `scalingBehavior` does not result in a one-to-one pixel mapping between the scaled swapchain image and the surface.
- `presentGravityY` is `0` or the y-axis direction in which swapchain image pixels gravitate relative to the surface when `scalingBehavior` does not result in a one-to-one pixel mapping between the scaled swapchain image and the surface.

## Description

If `scalingBehavior` is `0`, the result of presenting a swapchain image with dimensions that do not match the surface dimensions is implementation and platform-dependent. If `presentGravityX` or `presentGravityY` are `0`, the presentation gravity **must** match that defined by the native platform surface on platforms which define surface gravity.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentScalingCreateInfoKHR.html#_description)

## See Also

[VK\_EXT\_swapchain\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_swapchain_maintenance1.html), [VK\_KHR\_swapchain\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain_maintenance1.html), [VkPresentGravityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagsKHR.html), [VkPresentScalingFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagsKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

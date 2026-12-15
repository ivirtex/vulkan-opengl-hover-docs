[**vkCreateSwapchainKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSwapchainKHR.html) — Create a swapchain

To create a swapchain, call:

```c
// Provided by VK_KHR_swapchain
VkResult vkCreateSwapchainKHR(
    VkDevice device,
    const VkSwapchainCreateInfoKHR* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkSwapchainKHR* pSwapchain);
```

## Parameters

- `device` is the device to create the swapchain for.
- `pCreateInfo` is a pointer to a [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) structure specifying the parameters of the created swapchain.
- `pAllocator` is the allocator used for host memory allocated for the swapchain object when there is no more specific allocator available (see [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation)).
- `pSwapchain` is a pointer to a [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) handle in which the created swapchain object will be returned.

## Description

As mentioned above, if `vkCreateSwapchainKHR` succeeds, it will return a handle to a swapchain containing an array of at least `pCreateInfo->minImageCount` presentable images.

While acquired by the application, presentable images **can** be used in any way that equivalent non-presentable images **can** be used. A presentable image is equivalent to a non-presentable image created with the following [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) parameters:

`VkImageCreateInfo` Field Value

`flags`

[VK\_IMAGE\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) is set if [VK\_SWAPCHAIN\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) is set

[VK\_IMAGE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) is set if [VK\_SWAPCHAIN\_CREATE\_PROTECTED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) is set

[VK\_IMAGE\_CREATE\_MUTABLE\_FORMAT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) and [VK\_IMAGE\_CREATE\_EXTENDED\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) are both set if [VK\_SWAPCHAIN\_CREATE\_MUTABLE\_FORMAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) is set

[VK\_IMAGE\_CREATE\_MULTISAMPLED\_RENDER\_TO\_SINGLE\_SAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) is set if [VK\_SWAPCHAIN\_CREATE\_MULTISAMPLED\_RENDER\_TO\_SINGLE\_SAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) is set

all other bits are unset

`imageType`

[VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html)

`format`

`pCreateInfo->imageFormat`

`extent`

{`pCreateInfo->imageExtent.width`, `pCreateInfo->imageExtent.height`, `1`}

`mipLevels`

1

`arrayLayers`

`pCreateInfo->imageArrayLayers`

`samples`

[VK\_SAMPLE\_COUNT\_1\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html)

`tiling`

[VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)

`usage`

`pCreateInfo->imageUsage`

`sharingMode`

`pCreateInfo->imageSharingMode`

`queueFamilyIndexCount`

`pCreateInfo->queueFamilyIndexCount`

`pQueueFamilyIndices`

`pCreateInfo->pQueueFamilyIndices`

`initialLayout`

[VK\_IMAGE\_LAYOUT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

The `pCreateInfo->surface` **must** not be destroyed until after the swapchain is destroyed.

If `oldSwapchain` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), and the native window referred to by `pCreateInfo->surface` is already associated with a Vulkan swapchain, [VK\_ERROR\_NATIVE\_WINDOW\_IN\_USE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **must** be returned.

If `oldSwapchain` is a valid swapchain and there are outstanding calls to `vkWaitForPresent2KHR`, then `vkCreateSwapchainKHR` **may** block until those calls complete.

If the native window referred to by `pCreateInfo->surface` is already associated with a non-Vulkan graphics API surface, [VK\_ERROR\_NATIVE\_WINDOW\_IN\_USE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **must** be returned.

The native window referred to by `pCreateInfo->surface` **must** not become associated with a non-Vulkan graphics API surface before all associated Vulkan swapchains have been destroyed.

`vkCreateSwapchainKHR` will return [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if the logical device was lost. The `VkSwapchainKHR` is a child of the `device`, and **must** be destroyed before the `device`. However, `VkSurfaceKHR` is not a child of any `VkDevice` and is not affected by the lost device. After successfully recreating a `VkDevice`, the same `VkSurfaceKHR` **can** be used to create a new `VkSwapchainKHR`, provided the previous one was destroyed.

If the `oldSwapchain` parameter of `pCreateInfo` is a valid swapchain, which has exclusive full-screen access, that access is released from `pCreateInfo->oldSwapchain`. If the command succeeds in this case, the newly created swapchain will automatically acquire exclusive full-screen access from `pCreateInfo->oldSwapchain`.

> This implicit transfer is intended to avoid exiting and entering full-screen exclusive mode, which may otherwise cause unwanted visual updates to the display.

In some cases, swapchain creation **may** fail if exclusive full-screen mode is requested for application control, but for some implementation-specific reason exclusive full-screen access is unavailable for the particular combination of parameters provided. If this occurs, [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned.

> In particular, it will fail if the `imageExtent` member of `pCreateInfo` does not match the extents of the monitor. Other reasons for failure may include the application not being set as high-dpi aware, or if the physical device and monitor are not compatible in this mode.

If the `pNext` chain of [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) includes a [VkSwapchainPresentBarrierCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentBarrierCreateInfoNV.html) structure, then that structure includes additional swapchain creation parameters specific to the present barrier. Swapchain creation **may** fail if the state of the current system restricts the usage of the present barrier feature [VkSurfaceCapabilitiesPresentBarrierNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentBarrierNV.html), or a swapchain itself does not satisfy all the required conditions. In this scenario [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

When the [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) in [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) is a display surface, then the [VkDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeKHR.html) in display surface’s [VkDisplaySurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceCreateInfoKHR.html) is associated with a particular [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html). Swapchain creation **may** fail if that [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html) is not acquired by the application. In this scenario [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_COMPRESSION_EXHAUSTED_EXT`, `VK_ERROR_DEVICE_LOST`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_NATIVE_WINDOW_IN_USE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)

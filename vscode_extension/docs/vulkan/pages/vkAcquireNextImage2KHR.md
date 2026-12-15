[**vkAcquireNextImage2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImage2KHR.html) — Retrieve the index of the next available presentable image

To acquire an available presentable image to use, and retrieve the index of that image, call:

```c
// Provided by VK_VERSION_1_1 with VK_KHR_swapchain, VK_KHR_device_group with VK_KHR_swapchain
VkResult vkAcquireNextImage2KHR(
    VkDevice device,
    const VkAcquireNextImageInfoKHR* pAcquireInfo,
    uint32_t* pImageIndex);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `pAcquireInfo` is a pointer to a [VkAcquireNextImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAcquireNextImageInfoKHR.html) structure containing parameters of the acquire.
- `pImageIndex` is a pointer to a `uint32_t` value specifying the index of the next image to use.

## Description

If the `swapchain` has been created with the [VK\_SWAPCHAIN\_CREATE\_DEFERRED\_MEMORY\_ALLOCATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html) flag, the image whose index is returned in `pImageIndex` will be fully backed by memory before this call returns to the application.

### Valid Usage

- If [forward progress](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#swapchain-acquire-forward-progress) cannot be guaranteed for the `surface` used to create `swapchain`, the `timeout` member of `pAcquireInfo` **must** not be `UINT64_MAX`

### Return Codes

On success, this command returns

`VK_NOT_READY`, `VK_SUBOPTIMAL_KHR`, `VK_SUCCESS`, `VK_TIMEOUT`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_FULL_SCREEN_EXCLUSIVE_MODE_LOST_EXT`, `VK_ERROR_OUT_OF_DATE_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_device\_group](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group.html), [VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkAcquireNextImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAcquireNextImageInfoKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

[**vkReleaseSwapchainImagesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseSwapchainImagesKHR.html) — Release previously acquired but unused images

To release images previously acquired through [vkAcquireNextImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImage2KHR.html) or [vkAcquireNextImageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImageKHR.html), call:

```c
// Provided by VK_KHR_swapchain_maintenance1
VkResult vkReleaseSwapchainImagesKHR(
    VkDevice device,
    const VkReleaseSwapchainImagesInfoKHR* pReleaseInfo);
```

```c
// Provided by VK_EXT_swapchain_maintenance1
// Equivalent to vkReleaseSwapchainImagesKHR
VkResult vkReleaseSwapchainImagesEXT(
    VkDevice device,
    const VkReleaseSwapchainImagesInfoKHR* pReleaseInfo);
```

## Parameters

- `device` is the device associated with [VkReleaseSwapchainImagesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkReleaseSwapchainImagesInfoKHR.html)::`swapchain`.
- `pReleaseInfo` is a pointer to a [VkReleaseSwapchainImagesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkReleaseSwapchainImagesInfoKHR.html) structure containing parameters of the release.

## Description

Releasing an image releases its [acquisition](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#swapchain-wsi-acquisition). Only images that are not in use by the device **can** be released.

Releasing images is a read-only operation that will not affect the content of the released images. Upon reacquiring the image, the image contents and its layout will be the same as they were prior to releasing it. However, if a mechanism other than Vulkan is used to modify the platform window associated with the swapchain, the content of all presentable images in the swapchain becomes [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

> This functionality is useful during swapchain recreation, where acquired images from the old swapchain can be released instead of presented.

### Valid Usage

- Feature [`swapchainMaintenance1`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-swapchainMaintenance1) **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_swapchain\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_swapchain_maintenance1.html), [VK\_KHR\_swapchain\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain_maintenance1.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkReleaseSwapchainImagesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkReleaseSwapchainImagesInfoKHR.html)

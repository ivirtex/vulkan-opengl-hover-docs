[**VkPresentInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html) — Structure describing parameters of a queue presentation

The `VkPresentInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_swapchain
typedef struct VkPresentInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t waitSemaphoreCount;
    const VkSemaphore* pWaitSemaphores;
    uint32_t swapchainCount;
    const VkSwapchainKHR* pSwapchains;
    const uint32_t* pImageIndices;
    VkResult* pResults;
} VkPresentInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `waitSemaphoreCount` is the number of semaphores to wait for before issuing the present request. The number **may** be zero.
- `pWaitSemaphores` is `NULL` or a pointer to an array of [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) objects with `waitSemaphoreCount` entries, and specifies the semaphores to wait for before issuing the present request.
- `swapchainCount` is the number of swapchains being presented to by this command.
- `pSwapchains` is a pointer to an array of [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) objects with `swapchainCount` entries.
- `pImageIndices` is a pointer to an array of indices into the array of each swapchain’s presentable images, with `swapchainCount` entries. Each entry in this array identifies the image to present on the corresponding entry in the `pSwapchains` array.
- `pResults` is a pointer to an array of [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) typed elements with `swapchainCount` entries. Applications that do not need per-swapchain results **can** use `NULL` for `pResults`. If non-`NULL`, each entry in `pResults` will be set to the [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) for presenting the swapchain corresponding to the same index in `pSwapchains`.

## Description

Before an application **can** present an image, the image’s layout **must** be transitioned to the [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) layout, or for a shared presentable image the [VK\_IMAGE\_LAYOUT\_SHARED\_PRESENT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) layout.

> When transitioning the image to the appropriate layout, there is no need to delay subsequent processing, or perform any visibility operations (as [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) performs automatic visibility operations). To achieve this, the `dstAccessMask` member of the [VkImageMemoryBarrier](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier.html) **should** be `0`, and the `dstStageMask` parameter **should** be [VK\_PIPELINE\_STAGE\_BOTTOM\_OF\_PIPE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html).

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) of each [semaphore wait operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-waiting) defined by this structure includes presentation of each image indicated by `pSwapchains` and `pImageIndices`.

### Valid Usage

- Elements of `pSwapchains` **must** be unique
- Each element of `pImageIndices` **must** be the index of a presentable image acquired from the swapchain specified by the corresponding element of the `pSwapchains` array, and the presented image subresource **must** be in the [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_SHARED\_PRESENT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) layout at the time the operation is executed on a `VkDevice`
- If a [VkPresentIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentIdKHR.html) structure is included in the `pNext` chain, and the [`presentId`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentId) feature is not enabled, each `presentIds` entry in that structure **must** be NULL
- If the [`swapchainMaintenance1`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-swapchainMaintenance1) feature is not enabled, then the `pNext` chain **must** not include a [VkSwapchainPresentFenceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentFenceInfoKHR.html) structure
- If any element of the `pSwapchains` array has been created with [VkSwapchainPresentModesCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentModesCreateInfoKHR.html), all of the elements of this array **must** be created with [VkSwapchainPresentModesCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentModesCreateInfoKHR.html)
- If the `pNext` chain of this structure includes a [VkFrameBoundaryTensorsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryTensorsARM.html) structure then it **must** also include a [VkFrameBoundaryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryEXT.html) structure
- If a [VkPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html) structure is included in the `pNext` chain, and the [`presentId2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-presentId2) feature is not enabled, each `presentIds` entry in that structure **must** be zero
- If a [VkPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html) structure is included and contains non-zero presentIds, `presentId2Supported` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) in the [VkSurfaceCapabilitiesPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentId2KHR.html) structure returned by [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html) for the `surface`

### Host Synchronization

- Host access to each member of `pWaitSemaphores` **must** be externally synchronized
- Host access to each member of `pSwapchains` **must** be externally synchronized

## See Also

[VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html), [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html), [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html)

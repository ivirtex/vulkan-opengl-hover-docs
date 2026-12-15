[**vkDestroyVideoSessionParametersKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyVideoSessionParametersKHR.html) — Destroy video session parameters object

To destroy a video session parameters object, call:

```c
// Provided by VK_KHR_video_queue
void vkDestroyVideoSessionParametersKHR(
    VkDevice device,
    VkVideoSessionParametersKHR videoSessionParameters,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the video session parameters object.
- `videoSessionParameters` is the video session parameters object to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `videoSessionParameters` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `videoSessionParameters` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `videoSessionParameters` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `videoSessionParameters` **must** be externally synchronized

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersKHR.html)

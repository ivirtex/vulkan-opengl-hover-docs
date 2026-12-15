[**vkDestroyVideoSessionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyVideoSessionKHR.html) — Destroy video session object

To destroy a video session, call:

```c
// Provided by VK_KHR_video_queue
void vkDestroyVideoSessionKHR(
    VkDevice device,
    VkVideoSessionKHR videoSession,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the video session.
- `videoSession` is the video session to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `videoSession` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `videoSession` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `videoSession` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `videoSession` **must** be externally synchronized

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionKHR.html)

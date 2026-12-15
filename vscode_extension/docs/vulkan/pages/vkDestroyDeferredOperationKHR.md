[**vkDestroyDeferredOperationKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDeferredOperationKHR.html) — Destroy a deferred operation handle

When a deferred operation is completed, the application **can** destroy the tracking object by calling:

```c
// Provided by VK_KHR_deferred_host_operations
void vkDestroyDeferredOperationKHR(
    VkDevice device,
    VkDeferredOperationKHR operation,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the device which owns `operation`.
- `operation` is the completed operation to be destroyed.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- If `VkAllocationCallbacks` were provided when `operation` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `operation` was created, `pAllocator` **must** be `NULL`
- `operation` **must** be completed

### Host Synchronization

- Host access to `operation` **must** be externally synchronized

## See Also

[VK\_KHR\_deferred\_host\_operations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_deferred_host_operations.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

[**vkDestroyBuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyBuffer.html) — Destroy a buffer object

To destroy a buffer, call:

```c
// Provided by VK_VERSION_1_0
void vkDestroyBuffer(
    VkDevice device,
    VkBuffer buffer,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the buffer.
- `buffer` is the buffer to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `buffer`, either directly or via a `VkBufferView`, **must** have completed execution
- If `VkAllocationCallbacks` were provided when `buffer` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `buffer` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `buffer` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

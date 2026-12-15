[**vkDestroyCommandPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCommandPool.html) — Destroy a command pool object

To destroy a command pool, call:

```c
// Provided by VK_VERSION_1_0
void vkDestroyCommandPool(
    VkDevice device,
    VkCommandPool commandPool,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the command pool.
- `commandPool` is the handle of the command pool to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

## Description

When a pool is destroyed, all command buffers allocated from the pool are [freed](https://docs.vulkan.org/refpages/latest/refpages/source/vkFreeCommandBuffers.html).

Any primary command buffer allocated from another [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) that is in the [recording or executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) and has a secondary command buffer allocated from `commandPool` recorded into it, becomes [invalid](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

### Valid Usage

- All `VkCommandBuffer` objects allocated from `commandPool` **must** not be in the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)
- If `VkAllocationCallbacks` were provided when `commandPool` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `commandPool` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `commandPool` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

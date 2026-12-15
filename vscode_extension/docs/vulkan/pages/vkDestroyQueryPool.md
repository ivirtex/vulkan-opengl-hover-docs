[**vkDestroyQueryPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyQueryPool.html) — Destroy a query pool object

To destroy a query pool, call:

```c
// Provided by VK_VERSION_1_0
void vkDestroyQueryPool(
    VkDevice device,
    VkQueryPool queryPool,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the query pool.
- `queryPool` is the query pool to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `queryPool` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `queryPool` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `queryPool` was created, `pAllocator` **must** be `NULL`

> Applications **can** verify that `queryPool` **can** be destroyed by checking that `vkGetQueryPoolResults`() without the [VK\_QUERY\_RESULT\_PARTIAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) flag returns [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) for all queries that are used in command buffers submitted for execution.

### Host Synchronization

- Host access to `queryPool` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html)

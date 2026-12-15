[**vkDestroyDataGraphPipelineSessionARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDataGraphPipelineSessionARM.html) — Destroy a data graph pipeline session object

To destroy a data graph pipeline session, call:

```c
// Provided by VK_ARM_data_graph
void vkDestroyDataGraphPipelineSessionARM(
    VkDevice device,
    VkDataGraphPipelineSessionARM session,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the data graph pipeline session.
- `session` is the handle of the data graph pipeline session to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `session` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `session` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `session` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `session` **must** be externally synchronized

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

[**vkResetDescriptorPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetDescriptorPool.html) — Resets a descriptor pool object

To return all descriptor sets allocated from a given pool to the pool, rather than freeing individual descriptor sets, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkResetDescriptorPool(
    VkDevice device,
    VkDescriptorPool descriptorPool,
    VkDescriptorPoolResetFlags flags);
```

## Parameters

- `device` is the logical device that owns the descriptor pool.
- `descriptorPool` is the descriptor pool to be reset.
- `flags` is reserved for future use.

## Description

Resetting a descriptor pool recycles all of the resources from all of the descriptor sets allocated from the descriptor pool back to the descriptor pool, and the descriptor sets are implicitly freed.

### Valid Usage

- All uses of `descriptorPool` (via any allocated descriptor sets) **must** have completed execution

### Host Synchronization

- Host access to `descriptorPool` **must** be externally synchronized
- Host access to any `VkDescriptorSet` objects allocated from `descriptorPool` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPool.html), [VkDescriptorPoolResetFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolResetFlags.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

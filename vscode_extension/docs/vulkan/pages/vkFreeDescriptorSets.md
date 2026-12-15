[**vkFreeDescriptorSets**](https://docs.vulkan.org/refpages/latest/refpages/source/vkFreeDescriptorSets.html) — Free one or more descriptor sets

To free allocated descriptor sets, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkFreeDescriptorSets(
    VkDevice device,
    VkDescriptorPool descriptorPool,
    uint32_t descriptorSetCount,
    const VkDescriptorSet* pDescriptorSets);
```

## Parameters

- `device` is the logical device that owns the descriptor pool.
- `descriptorPool` is the descriptor pool from which the descriptor sets were allocated.
- `descriptorSetCount` is the number of elements in the `pDescriptorSets` array.
- `pDescriptorSets` is a pointer to an array of handles to [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html) objects.

## Description

After calling `vkFreeDescriptorSets`, all descriptor sets in `pDescriptorSets` are invalid.

### Valid Usage

- All submitted commands that refer to any element of `pDescriptorSets` **must** have completed execution
- `pDescriptorSets` **must** be a valid pointer to an array of `descriptorSetCount` `VkDescriptorSet` handles, each element of which **must** either be a valid handle or [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- `descriptorPool` **must** have been created with the [VK\_DESCRIPTOR\_POOL\_CREATE\_FREE\_DESCRIPTOR\_SET\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) flag

### Host Synchronization

- Host access to `descriptorPool` **must** be externally synchronized
- Host access to each member of `pDescriptorSets` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPool.html), [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

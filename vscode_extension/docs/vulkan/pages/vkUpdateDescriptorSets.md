[**vkUpdateDescriptorSets**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateDescriptorSets.html) — Update the contents of a descriptor set object

Once allocated, descriptor sets **can** be updated with a combination of write and copy operations. To update descriptor sets, call:

```c
// Provided by VK_VERSION_1_0
void vkUpdateDescriptorSets(
    VkDevice device,
    uint32_t descriptorWriteCount,
    const VkWriteDescriptorSet* pDescriptorWrites,
    uint32_t descriptorCopyCount,
    const VkCopyDescriptorSet* pDescriptorCopies);
```

## Parameters

- `device` is the logical device that updates the descriptor sets.
- `descriptorWriteCount` is the number of elements in the `pDescriptorWrites` array.
- `pDescriptorWrites` is a pointer to an array of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html) structures describing the descriptor sets to write to.
- `descriptorCopyCount` is the number of elements in the `pDescriptorCopies` array.
- `pDescriptorCopies` is a pointer to an array of [VkCopyDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyDescriptorSet.html) structures describing the descriptor sets to copy between.

## Description

The operations described by `pDescriptorWrites` are performed first, followed by the operations described by `pDescriptorCopies`. Within each array, the operations are performed in the order they appear in the array.

Each element in the `pDescriptorWrites` array describes an operation updating the descriptor set using descriptors for resources specified in the structure.

Each element in the `pDescriptorCopies` array is a [VkCopyDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyDescriptorSet.html) structure describing an operation copying descriptors between sets.

If the `dstSet` member of any element of `pDescriptorWrites` or `pDescriptorCopies` is bound, accessed, or modified by any command that was recorded to a command buffer which is currently in the [recording or executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle), and any of the descriptor bindings that are updated were not created with the [VK\_DESCRIPTOR\_BINDING\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html) or [VK\_DESCRIPTOR\_BINDING\_UPDATE\_UNUSED\_WHILE\_PENDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html) bits set, that command buffer becomes [invalid](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

Copying a descriptor from a descriptor set does not constitute a use of the referenced resource or view, as it is the reference itself that is copied. Applications **can** copy a descriptor referencing a destroyed resource, and it **can** copy a [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) descriptor. The destination descriptor becomes [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) in both cases.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateDescriptorSets.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCopyDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyDescriptorSet.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)

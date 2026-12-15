[**VkWriteDescriptorSet**](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html) — Structure specifying the parameters of a descriptor set write operation

The `VkWriteDescriptorSet` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkWriteDescriptorSet {
    VkStructureType sType;
    const void* pNext;
    VkDescriptorSet dstSet;
    uint32_t dstBinding;
    uint32_t dstArrayElement;
    uint32_t descriptorCount;
    VkDescriptorType descriptorType;
    const VkDescriptorImageInfo* pImageInfo;
    const VkDescriptorBufferInfo* pBufferInfo;
    const VkBufferView* pTexelBufferView;
} VkWriteDescriptorSet;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dstSet` is the destination descriptor set to update.
- `dstBinding` is the descriptor binding within that set.
- `dstArrayElement` is the starting element in that array. If the descriptor binding identified by `dstSet` and `dstBinding` has a descriptor type of [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) then `dstArrayElement` specifies the starting byte offset within the binding.
- `descriptorCount` is the number of descriptors to update. If the descriptor binding identified by `dstSet` and `dstBinding` has a descriptor type of [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), then `descriptorCount` specifies the number of bytes to update. Otherwise, `descriptorCount` is one of

  - the number of elements in `pImageInfo`
  - the number of elements in `pBufferInfo`
  - the number of elements in `pTexelBufferView`
  - a value matching the `dataSize` member of a [VkWriteDescriptorSetInlineUniformBlock](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetInlineUniformBlock.html) structure in the `pNext` chain
  - a value matching the `accelerationStructureCount` of a [VkWriteDescriptorSetAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetAccelerationStructureKHR.html) or [VkWriteDescriptorSetAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetAccelerationStructureNV.html) structure in the `pNext` chain
  - a value matching the `descriptorCount` of a [VkWriteDescriptorSetTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetTensorARM.html) structure in the `pNext` chain
- `descriptorType` is a [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifying the type of each descriptor in `pImageInfo`, `pBufferInfo`, or `pTexelBufferView`, as described below. If `VkDescriptorSetLayoutBinding` for `dstSet` at `dstBinding` is not equal to [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), `descriptorType` **must** be the same type as the `descriptorType` specified in `VkDescriptorSetLayoutBinding` for `dstSet` at `dstBinding`. The type of the descriptor also controls which array the descriptors are taken from.
- `pImageInfo` is a pointer to an array of [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html) structures or is ignored, as described below.
- `pBufferInfo` is a pointer to an array of [VkDescriptorBufferInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBufferInfo.html) structures or is ignored, as described below.
- `pTexelBufferView` is a pointer to an array of [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) handles as described in the [Buffer Views](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-buffer-views) section or is ignored, as described below.

## Description

Members of `pImageInfo`, `pBufferInfo` and `pTexelBufferView` are only accessed by the implementation when they correspond to a descriptor type being defined - otherwise they are ignored. The members accessed are as follows for each descriptor type:

- For [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), only the `sampler` member of each element of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)::`pImageInfo` is accessed.
- For [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), only the `imageView` and `imageLayout` members of each element of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)::`pImageInfo` are accessed.
- For [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), all members of each element of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)::`pImageInfo` are accessed.
- For [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), all members of each element of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)::`pBufferInfo` are accessed.
- For [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), each element of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)::`pTexelBufferView` is accessed.

When updating descriptor sets with a `descriptorType` of [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), none of the `pImageInfo`, `pBufferInfo`, or `pTexelBufferView` members are accessed, instead the source data of the descriptor update operation is taken from the [VkWriteDescriptorSetInlineUniformBlock](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetInlineUniformBlock.html) structure in the `pNext` chain of `VkWriteDescriptorSet`. When updating descriptor sets with a `descriptorType` of [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), none of the `pImageInfo`, `pBufferInfo`, or `pTexelBufferView` members are accessed, instead the source data of the descriptor update operation is taken from the [VkWriteDescriptorSetAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetAccelerationStructureKHR.html) structure in the `pNext` chain of `VkWriteDescriptorSet`. When updating descriptor sets with a `descriptorType` of [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), none of the `pImageInfo`, `pBufferInfo`, or `pTexelBufferView` members are accessed, instead the source data of the descriptor update operation is taken from the [VkWriteDescriptorSetAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetAccelerationStructureNV.html) structure in the `pNext` chain of `VkWriteDescriptorSet`. When updating descriptor sets with a `descriptorType` of [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), none of the `pImageInfo`, `pBufferInfo`, or `pTexelBufferView` members are accessed, instead the source data of the descriptor update operation is taken from the instance of [VkWriteDescriptorSetTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetTensorARM.html) in the `pNext` chain of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html).

If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, the buffer, acceleration structure, tensor, imageView, or bufferView **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). Loads from a null descriptor return zero values and stores and atomics to a null descriptor are discarded. A null acceleration structure descriptor results in the miss shader being invoked.

If the destination descriptor is a mutable descriptor, the active descriptor type for the destination descriptor becomes `descriptorType`.

## Consecutive Binding Updates

If the `dstBinding` has fewer than `descriptorCount` array elements remaining starting from `dstArrayElement`, then the remainder will be used to update the subsequent binding - `dstBinding`+1 starting at array element zero. If a binding has a `descriptorCount` of zero, it is skipped. This behavior applies recursively, with the update affecting consecutive bindings as needed to update all `descriptorCount` descriptors. Consecutive bindings **must** have identical [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkDescriptorBindingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBits.html), and immutable samplers references. In addition, if the [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) is [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), the supported descriptor types in [VkMutableDescriptorTypeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeCreateInfoEXT.html) **must** be equally defined.

> The same behavior applies to bindings with a descriptor type of [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) where `descriptorCount` specifies the number of bytes to update while `dstArrayElement` specifies the starting byte offset, thus in this case if the `dstBinding` has a smaller byte size than the sum of `dstArrayElement` and `descriptorCount`, then the remainder will be used to update the subsequent binding - `dstBinding`+1 starting at offset zero. This falls out as a special case of the above rule.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html#_description)

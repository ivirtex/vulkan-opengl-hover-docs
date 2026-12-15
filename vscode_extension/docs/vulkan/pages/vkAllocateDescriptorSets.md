[**vkAllocateDescriptorSets**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateDescriptorSets.html) — Allocate one or more descriptor sets

To allocate descriptor sets from a descriptor pool, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkAllocateDescriptorSets(
    VkDevice device,
    const VkDescriptorSetAllocateInfo* pAllocateInfo,
    VkDescriptorSet* pDescriptorSets);
```

## Parameters

- `device` is the logical device that owns the descriptor pool.
- `pAllocateInfo` is a pointer to a [VkDescriptorSetAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAllocateInfo.html) structure describing parameters of the allocation.
- `pDescriptorSets` is a pointer to an array of [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html) handles in which the resulting descriptor set objects are returned.

## Description

The allocated descriptor sets are returned in `pDescriptorSets`.

When a descriptor set is allocated, the initial state is largely uninitialized and all descriptors are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison), with the exception that samplers with a non-null `pImmutableSamplers` are initialized on allocation. Descriptors also become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) if the underlying resource or view object is destroyed. Descriptor sets containing [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) descriptors **can** still be bound and used, subject to the following conditions:

- For descriptor set bindings created with the [VK\_DESCRIPTOR\_BINDING\_PARTIALLY\_BOUND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html) bit set, all descriptors in that binding that are dynamically used **must** have been populated before the descriptor set is [consumed](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-binding).
- For descriptor set bindings created without the [VK\_DESCRIPTOR\_BINDING\_PARTIALLY\_BOUND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html) bit set, all descriptors in that binding that are statically used **must** have been populated before the descriptor set is [consumed](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-binding).
- Descriptor bindings with descriptor type of [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) **can** be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) when the descriptor set is [consumed](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-binding); though values in that block will also be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison):.
- Entries that are not used by a pipeline **can** have [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) descriptors.

If a call to `vkAllocateDescriptorSets` would cause the total number of descriptor sets allocated from the pool to exceed the value of [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`maxSets` used to create `pAllocateInfo->descriptorPool`, then the allocation **may** fail due to lack of space in the descriptor pool. Similarly, the allocation **may** fail due to lack of space if the call to `vkAllocateDescriptorSets` would cause the number of any given descriptor type to exceed the sum of all the `descriptorCount` members of each element of [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html)::`pPoolSizes` with a `type` equal to that type.

Additionally, the allocation **may** also fail if a call to `vkAllocateDescriptorSets` would cause the total number of inline uniform block bindings allocated from the pool to exceed the value of [VkDescriptorPoolInlineUniformBlockCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolInlineUniformBlockCreateInfo.html)::`maxInlineUniformBlockBindings` used to create the descriptor pool.

If the allocation fails due to no more space in the descriptor pool, and not because of system or device memory exhaustion, then [VK\_ERROR\_OUT\_OF\_POOL\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **must** be returned.

`vkAllocateDescriptorSets` **can** be used to create multiple descriptor sets. If the creation of any of those descriptor sets fails, then the implementation **must** destroy all successfully created descriptor set objects from this command, set all entries of the `pDescriptorSets` array to [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) and return the error.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_FRAGMENTED_POOL`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_OUT_OF_POOL_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html), [VkDescriptorSetAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAllocateInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

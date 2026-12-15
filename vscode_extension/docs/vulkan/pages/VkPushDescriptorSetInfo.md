[**VkPushDescriptorSetInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetInfo.html) — Structure specifying a descriptor set push operation

The `VkPushDescriptorSetInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPushDescriptorSetInfo {
    VkStructureType sType;
    const void* pNext;
    VkShaderStageFlags stageFlags;
    VkPipelineLayout layout;
    uint32_t set;
    uint32_t descriptorWriteCount;
    const VkWriteDescriptorSet* pDescriptorWrites;
} VkPushDescriptorSetInfo;
```

```c
// Provided by VK_KHR_maintenance6 with VK_KHR_push_descriptor
// Equivalent to VkPushDescriptorSetInfo
typedef VkPushDescriptorSetInfo VkPushDescriptorSetInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stageFlags` is a bitmask of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifying the shader stages that will use the descriptors.
- `layout` is a [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) object used to program the bindings. If the [`dynamicPipelineLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicPipelineLayout) feature is enabled, `layout` **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) and the layout **must** be specified by chaining a [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) structure off the `pNext`.
- `set` is the set number of the descriptor set in the pipeline layout that will be updated.
- `descriptorWriteCount` is the number of elements in the `pDescriptorWrites` array.
- `pDescriptorWrites` is a pointer to an array of [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html) structures describing the descriptors to be updated.

## Description

If `stageFlags` specifies a subset of all stages corresponding to one or more pipeline bind points, the binding operation still affects all stages corresponding to the given pipeline bind point(s) as if the equivalent original version of this command had been called with the same parameters. For example, specifying a `stageFlags` value of [VK\_SHADER\_STAGE\_VERTEX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) | [VK\_SHADER\_STAGE\_FRAGMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) | [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) is equivalent to calling the original version of this command once with [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) and once with [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html).

### Valid Usage

- `set` **must** be less than [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html)::`setLayoutCount` provided when `layout` was created
- `set` **must** be the unique set number in the pipeline layout that uses a descriptor set layout that was created with [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PUSH\_DESCRIPTOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html)
- For each element i where `pDescriptorWrites`\[i].`descriptorType` is [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), `pDescriptorWrites`\[i].`pImageInfo` **must** be a valid pointer to an array of `pDescriptorWrites`\[i].`descriptorCount` valid `VkDescriptorImageInfo` structures

<!--THE END-->

- If the [`dynamicPipelineLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicPipelineLayout) feature is not enabled, `layout` **must** be a valid [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) handle
- If `layout` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the `pNext` chain **must** include a valid [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) structure

## See Also

[VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html), [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html), [vkCmdPushDescriptorSet2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSet2.html), [vkCmdPushDescriptorSet2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSet2.html)

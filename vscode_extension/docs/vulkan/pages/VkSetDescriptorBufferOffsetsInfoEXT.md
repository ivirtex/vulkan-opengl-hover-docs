[**VkSetDescriptorBufferOffsetsInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetDescriptorBufferOffsetsInfoEXT.html) — Structure specifying descriptor buffer offsets to set in a command buffer

The `VkSetDescriptorBufferOffsetsInfoEXT` structure is defined as:

```c
// Provided by VK_KHR_maintenance6 with VK_EXT_descriptor_buffer
typedef struct VkSetDescriptorBufferOffsetsInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkShaderStageFlags stageFlags;
    VkPipelineLayout layout;
    uint32_t firstSet;
    uint32_t setCount;
    const uint32_t* pBufferIndices;
    const VkDeviceSize* pOffsets;
} VkSetDescriptorBufferOffsetsInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stageFlags` is a bitmask of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifying the shader stages the descriptor sets will be bound to.
- `layout` is a [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) object used to program the bindings. If the [`dynamicPipelineLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicPipelineLayout) feature is enabled, `layout` **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) and the layout **must** be specified by chaining [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) structure off the `pNext`.
- `firstSet` is the number of the first set to be bound.
- `setCount` is the number of elements in the `pBufferIndices` and `pOffsets` arrays.
- `pBufferIndices` is a pointer to an array of indices into the descriptor buffer binding points set by [vkCmdBindDescriptorBuffersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorBuffersEXT.html).
- `pOffsets` is a pointer to an array of [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) offsets to apply to the bound descriptor buffers.

## Description

If `stageFlags` specifies a subset of all stages corresponding to one or more pipeline bind points, the binding operation still affects all stages corresponding to the given pipeline bind point(s) as if the equivalent original version of this command had been called with the same parameters. For example, specifying a `stageFlags` value of [VK\_SHADER\_STAGE\_VERTEX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) | [VK\_SHADER\_STAGE\_FRAGMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) | [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) is equivalent to calling the original version of this command once with [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) and once with [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetDescriptorBufferOffsetsInfoEXT.html#_description)

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdSetDescriptorBufferOffsets2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDescriptorBufferOffsets2EXT.html)

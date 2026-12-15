[**VkIndirectExecutionSetPipelineInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetPipelineInfoEXT.html) — Struct specifying parameters of a newly created indirect execution set containing only pipelines

The `VkIndirectExecutionSetPipelineInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkIndirectExecutionSetPipelineInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkPipeline initialPipeline;
    uint32_t maxPipelineCount;
} VkIndirectExecutionSetPipelineInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `initialPipeline` is the initial pipeline for the set. This pipeline will be automatically added to the set at index `0`.
- `maxPipelineCount` is the maximum number of pipelines stored in the set.

## Description

The characteristics of `initialPipeline` will be used to validate all pipelines added to the set even if they are removed from the set or destroyed.

When an Indirect Execution Set created with pipelines is used, `initialPipeline` constitutes the initial shader state.

### Valid Usage

- If [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT.html)::`supportedIndirectCommandsShaderStagesPipelineBinding` does not contain [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), the [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) of `initialPipeline` **must** not be [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- If [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT.html)::`supportedIndirectCommandsShaderStagesPipelineBinding` does not contain [VK\_SHADER\_STAGE\_FRAGMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), the [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) of `initialPipeline` **must** not be [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- If [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT.html)::`supportedIndirectCommandsShaderStagesPipelineBinding` does not contain ray tracing stages, the [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) of `initialPipeline` **must** not be [VK\_PIPELINE\_BIND\_POINT\_RAY\_TRACING\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- `maxPipelineCount` **must** be between `1` and `VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT`::`maxIndirectPipelineCount`
- `initialPipeline` **must** not use descriptors of type [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `initialPipeline` **must** have been created with [VK\_PIPELINE\_CREATE\_2\_INDIRECT\_BINDABLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectExecutionSetInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetInfoEXT.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

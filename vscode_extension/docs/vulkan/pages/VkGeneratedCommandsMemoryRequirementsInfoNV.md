[**VkGeneratedCommandsMemoryRequirementsInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsMemoryRequirementsInfoNV.html) — Structure specifying parameters for the reservation of preprocess buffer space

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkGeneratedCommandsMemoryRequirementsInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkPipelineBindPoint pipelineBindPoint;
    VkPipeline pipeline;
    VkIndirectCommandsLayoutNV indirectCommandsLayout;
    uint32_t maxSequencesCount;
} VkGeneratedCommandsMemoryRequirementsInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pipelineBindPoint` is the [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) of the `pipeline` that this buffer memory is intended to be used with during the execution.
- `pipeline` is the [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) that this buffer memory is intended to be used with during the execution.
- `indirectCommandsLayout` is the [VkIndirectCommandsLayoutNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutNV.html) that this buffer memory is intended to be used with.
- `maxSequencesCount` is the maximum number of sequences that this buffer memory in combination with the other state provided **can** be used with.

### Valid Usage

- `maxSequencesCount` **must** be less than or equal to [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV.html)::`maxIndirectSequenceCount`
- If `pipelineBindPoint` is of type [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html), then `pipeline` **must** be a valid [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) handle
- If `pipelineBindPoint` is of type [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html), and the `indirectCommandsLayout` was not created with a [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PIPELINE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) token, then the `pipeline` **must** be a valid [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) handle
- If `pipelineBindPoint` is of type [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html), and the `indirectCommandsLayout` contains a [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PIPELINE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) token, then the `pipeline` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkIndirectCommandsLayoutNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutNV.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetGeneratedCommandsMemoryRequirementsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGeneratedCommandsMemoryRequirementsNV.html)

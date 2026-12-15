[**VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV.html) — Structure describing device-generated commands properties that can be supported by an implementation

The `VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV {
    VkStructureType sType;
    void* pNext;
    uint32_t maxGraphicsShaderGroupCount;
    uint32_t maxIndirectSequenceCount;
    uint32_t maxIndirectCommandsTokenCount;
    uint32_t maxIndirectCommandsStreamCount;
    uint32_t maxIndirectCommandsTokenOffset;
    uint32_t maxIndirectCommandsStreamStride;
    uint32_t minSequencesCountBufferOffsetAlignment;
    uint32_t minSequencesIndexBufferOffsetAlignment;
    uint32_t minIndirectCommandsBufferOffsetAlignment;
} VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxGraphicsShaderGroupCount` is the maximum number of shader groups in [VkGraphicsPipelineShaderGroupsCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineShaderGroupsCreateInfoNV.html).
- `maxIndirectSequenceCount` is the maximum number of sequences in [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html) and in [VkGeneratedCommandsMemoryRequirementsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsMemoryRequirementsInfoNV.html).
- `maxIndirectCommandsTokenCount` is the maximum number of tokens in [VkIndirectCommandsLayoutCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoNV.html).
- `maxIndirectCommandsStreamCount` is the maximum number of streams in [VkIndirectCommandsLayoutCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoNV.html).
- `maxIndirectCommandsTokenOffset` is the maximum offset in [VkIndirectCommandsLayoutTokenNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html).
- `maxIndirectCommandsStreamStride` is the maximum stream stride in [VkIndirectCommandsLayoutCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoNV.html).
- `minSequencesCountBufferOffsetAlignment` is the minimum alignment for memory addresses which **can** be used in [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html).
- `minSequencesIndexBufferOffsetAlignment` is the minimum alignment for memory addresses which **can** be used in [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html).
- `minIndirectCommandsBufferOffsetAlignment` is the minimum alignment for memory addresses used in [VkIndirectCommandsStreamNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsStreamNV.html), and as preprocess buffer in [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html).

## Description

If the `VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

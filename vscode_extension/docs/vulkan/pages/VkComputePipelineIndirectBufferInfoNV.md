[**VkComputePipelineIndirectBufferInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineIndirectBufferInfoNV.html) — Structure describing the device address where pipeline's metadata will be saved

The `VkComputePipelineIndirectBufferInfoNV` structure is defined as:

```c
// Provided by VK_NV_device_generated_commands_compute
typedef struct VkComputePipelineIndirectBufferInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkDeviceAddress deviceAddress;
    VkDeviceSize size;
    VkDeviceAddress pipelineDeviceAddressCaptureReplay;
} VkComputePipelineIndirectBufferInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `deviceAddress` is the address where the pipeline’s metadata will be stored.
- `size` is the size of pipeline’s metadata that was queried using [vkGetPipelineIndirectMemoryRequirementsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineIndirectMemoryRequirementsNV.html).
- `pipelineDeviceAddressCaptureReplay` is the device address where pipeline’s metadata was originally saved and can now be used to re-populate `deviceAddress` for replay.

## Description

If `pipelineDeviceAddressCaptureReplay` is zero, no specific address is requested. If `pipelineDeviceAddressCaptureReplay` is not zero, then it **must** be an address retrieved from an identically created pipeline on the same implementation. The pipeline metadata **must** also be placed on an identically created buffer and at the same offset using the [vkCmdUpdatePipelineIndirectBufferNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdUpdatePipelineIndirectBufferNV.html) command.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineIndirectBufferInfoNV.html#_description)

## See Also

[VK\_NV\_device\_generated\_commands\_compute](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands_compute.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

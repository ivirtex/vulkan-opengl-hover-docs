[**VkPipelineIndirectDeviceAddressInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineIndirectDeviceAddressInfoNV.html) — Structure specifying the pipeline to query an address for

The `VkPipelineIndirectDeviceAddressInfoNV` structure is defined as:

```c
// Provided by VK_NV_device_generated_commands_compute
typedef struct VkPipelineIndirectDeviceAddressInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkPipelineBindPoint pipelineBindPoint;
    VkPipeline pipeline;
} VkPipelineIndirectDeviceAddressInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pipelineBindPoint` is a [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) value specifying the type of pipeline whose device address is being queried.
- `pipeline` specifies the pipeline whose device address is being queried.

### Valid Usage

- The provided `pipelineBindPoint` **must** be of type [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- `pipeline` **must** have been created with flag [VK\_PIPELINE\_CREATE\_INDIRECT\_BINDABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) set
- `pipeline` **must** have been created with a [VkComputePipelineIndirectBufferInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineIndirectBufferInfoNV.html) structure specifying a valid address where its metadata will be saved

## See Also

[VK\_NV\_device\_generated\_commands\_compute](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands_compute.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPipelineIndirectDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineIndirectDeviceAddressNV.html)

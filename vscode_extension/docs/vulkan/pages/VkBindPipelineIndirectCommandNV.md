[**VkBindPipelineIndirectCommandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindPipelineIndirectCommandNV.html) — Structure specifying input data for the compute pipeline dispatch token

The `VkBindPipelineIndirectCommandNV` structure specifies the input data for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PIPELINE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) token.

```c
// Provided by VK_NV_device_generated_commands_compute
typedef struct VkBindPipelineIndirectCommandNV {
    VkDeviceAddress pipelineAddress;
} VkBindPipelineIndirectCommandNV;
```

## Members

- `pipelineAddress` specifies the pipeline address of the compute pipeline that will be used in device generated rendering.

### Valid Usage

- The [`VkPhysicalDeviceDeviceGeneratedCommandsComputeFeaturesNV`::`deviceGeneratedComputePipelines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceGeneratedComputePipelines) feature **must** be enabled
- The referenced pipeline **must** have been created with [VK\_PIPELINE\_CREATE\_INDIRECT\_BINDABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- The referenced pipeline **must** have been updated with [vkCmdUpdatePipelineIndirectBufferNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdUpdatePipelineIndirectBufferNV.html)
- The referenced pipeline’s address **must** have been queried with [vkGetPipelineIndirectDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineIndirectDeviceAddressNV.html)

## See Also

[VK\_NV\_device\_generated\_commands\_compute](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands_compute.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)

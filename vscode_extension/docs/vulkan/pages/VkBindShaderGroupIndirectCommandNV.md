[**VkBindShaderGroupIndirectCommandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindShaderGroupIndirectCommandNV.html) — Structure specifying input data for a single shader group command token

The `VkBindShaderGroupIndirectCommandNV` structure specifies the input data for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SHADER\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) token.

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkBindShaderGroupIndirectCommandNV {
    uint32_t groupIndex;
} VkBindShaderGroupIndirectCommandNV;
```

## Members

- `groupIndex` specifies which shader group of the current bound graphics pipeline is used.

### Valid Usage

- The current bound graphics pipeline, as well as the pipelines it may reference, **must** have been created with [VK\_PIPELINE\_CREATE\_INDIRECT\_BINDABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- `groupIndex` **must** be within range of the accessible shader groups of the current bound graphics pipeline. See [vkCmdBindPipelineShaderGroupNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipelineShaderGroupNV.html) for further details

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html)

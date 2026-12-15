[**VkIndirectExecutionSetInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetInfoEXT.html) — Union specifying parameters of a newly created indirect execution set

The `VkIndirectExecutionSetInfoEXT` union is defined as:

```c
// Provided by VK_EXT_device_generated_commands
typedef union VkIndirectExecutionSetInfoEXT {
    const VkIndirectExecutionSetPipelineInfoEXT* pPipelineInfo;
    const VkIndirectExecutionSetShaderInfoEXT* pShaderInfo;
} VkIndirectExecutionSetInfoEXT;
```

## Members

- `pPipelineInfo` is a pointer to a [VkIndirectExecutionSetPipelineInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetPipelineInfoEXT.html) structure containing pipeline layout information for the set.
- `pShaderInfo` is a pointer to a [VkIndirectExecutionSetShaderInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderInfoEXT.html) structure containing shader object layout information for the set.

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectExecutionSetCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetCreateInfoEXT.html), [VkIndirectExecutionSetPipelineInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetPipelineInfoEXT.html), [VkIndirectExecutionSetShaderInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderInfoEXT.html)

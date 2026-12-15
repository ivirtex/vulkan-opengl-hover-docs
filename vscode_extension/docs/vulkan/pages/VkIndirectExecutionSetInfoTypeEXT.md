[**VkIndirectExecutionSetInfoTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetInfoTypeEXT.html) — Enum specifying allowed usage of an indirect execution set

Values which **can** be set in [VkIndirectExecutionSetCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetCreateInfoEXT.html)::`type`, specifying contents of an indirect execution set, are:

```c
// Provided by VK_EXT_device_generated_commands
typedef enum VkIndirectExecutionSetInfoTypeEXT {
    VK_INDIRECT_EXECUTION_SET_INFO_TYPE_PIPELINES_EXT = 0,
    VK_INDIRECT_EXECUTION_SET_INFO_TYPE_SHADER_OBJECTS_EXT = 1,
} VkIndirectExecutionSetInfoTypeEXT;
```

## Description

- [VK\_INDIRECT\_EXECUTION\_SET\_INFO\_TYPE\_PIPELINES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetInfoTypeEXT.html) specifies that the indirect execution set contains [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) objects.
- [VK\_INDIRECT\_EXECUTION\_SET\_INFO\_TYPE\_SHADER\_OBJECTS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetInfoTypeEXT.html) specifies that the indirect execution set contains [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html) objects.

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsExecutionSetTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsExecutionSetTokenEXT.html), [VkIndirectExecutionSetCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetCreateInfoEXT.html)

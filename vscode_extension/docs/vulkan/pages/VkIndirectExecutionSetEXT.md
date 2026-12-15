[**VkIndirectExecutionSetEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html) — Opaque handle to an indirect execution set object

Indirect Execution Sets contain sets of pipelines or shader objects which can be bound individually.

```c
// Provided by VK_EXT_device_generated_commands
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkIndirectExecutionSetEXT)
```

## Description

Indirect Execution Sets allow the device to bind different shaders and pipeline states using [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#device-generated-commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#device-generated-commands).

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html), [VkGeneratedCommandsMemoryRequirementsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsMemoryRequirementsInfoEXT.html), [vkCreateIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateIndirectExecutionSetEXT.html), [vkDestroyIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyIndirectExecutionSetEXT.html), [vkUpdateIndirectExecutionSetPipelineEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetPipelineEXT.html), [vkUpdateIndirectExecutionSetShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetShaderEXT.html)

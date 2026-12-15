[**VkShaderModule**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) — Opaque handle to a shader module object

*Shader modules* contain *shader code* and one or more entry points. Shaders are selected from a shader module by specifying an entry point as part of [pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines) creation. The stages of a pipeline **can** use shaders that come from different modules. The shader code defining a shader module **must** be in the SPIR-V format, as described by the [Vulkan Environment for SPIR-V](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv) appendix.

Shader modules are represented by `VkShaderModule` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkShaderModule)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDataGraphPipelineShaderModuleCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineShaderModuleCreateInfoARM.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [vkCreateShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShaderModule.html), [vkDestroyShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyShaderModule.html), [vkGetShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleIdentifierEXT.html)

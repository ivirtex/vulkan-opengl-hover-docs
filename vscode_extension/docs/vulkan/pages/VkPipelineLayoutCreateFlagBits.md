[**VkPipelineLayoutCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) — Pipeline layout creation flag bits

```c
// Provided by VK_VERSION_1_0, VK_EXT_graphics_pipeline_library
typedef enum VkPipelineLayoutCreateFlagBits {
  // Provided by VK_KHR_maintenance11 with VK_EXT_shader_object, VK_EXT_graphics_pipeline_library
    VK_PIPELINE_LAYOUT_CREATE_INDEPENDENT_SETS_BIT_EXT = 0x00000002,
  // Provided by VK_KHR_maintenance11 with VK_EXT_shader_object and (VK_EXT_mesh_shader or VK_NV_mesh_shader)
    VK_PIPELINE_LAYOUT_CREATE_NO_TASK_SHADER_BIT_KHR = 0x00000004,
} VkPipelineLayoutCreateFlagBits;
```

## Description

- [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) specifies that implementations **must** ensure that the properties and/or absence of a particular descriptor set do not influence any other properties of the pipeline layout. This allows pipeline libraries linked without [VK\_PIPELINE\_CREATE\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) to be created with a subset of the total descriptor sets.
- [VK\_PIPELINE\_LAYOUT\_CREATE\_NO\_TASK\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html), when used in combination with [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html), specifies that this pipeline layout will only be used to draw with shader objects created with [VK\_SHADER\_CREATE\_NO\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html).

## See Also

[VK\_EXT\_graphics\_pipeline\_library](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_graphics_pipeline_library.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineLayoutCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlags.html)

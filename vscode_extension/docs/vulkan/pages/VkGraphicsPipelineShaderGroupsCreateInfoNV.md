[**VkGraphicsPipelineShaderGroupsCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineShaderGroupsCreateInfoNV.html) — Structure specifying parameters of a newly created multi shader group pipeline

The `VkGraphicsPipelineShaderGroupsCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkGraphicsPipelineShaderGroupsCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t groupCount;
    const VkGraphicsShaderGroupCreateInfoNV* pGroups;
    uint32_t pipelineCount;
    const VkPipeline* pPipelines;
} VkGraphicsPipelineShaderGroupsCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `groupCount` is the number of elements in the `pGroups` array.
- `pGroups` is a pointer to an array of [VkGraphicsShaderGroupCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsShaderGroupCreateInfoNV.html) structures specifying which state of the original [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html) each shader group overrides.
- `pipelineCount` is the number of elements in the `pPipelines` array.
- `pPipelines` is a pointer to an array of graphics `VkPipeline` structures which are referenced within the created pipeline, including all their shader groups.

## Description

When referencing shader groups by index, groups defined in the referenced pipelines are treated as if they were defined as additional entries in `pGroups`. They are appended in the order they appear in the `pPipelines` array and in the `pGroups` array when those pipelines were defined.

The application **must** maintain the lifetime of all such referenced pipelines based on the pipelines that make use of them.

### Valid Usage

- `groupCount` **must** be at least `1` and as maximum `VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV`::`maxGraphicsShaderGroupCount`
- The sum of `groupCount` including those groups added from referenced `pPipelines` **must** also be as maximum `VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV`::`maxGraphicsShaderGroupCount`
- The state of the first element of `pGroups` **must** match its equivalent within the parent’s [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)
- Each element of `pGroups` **must** in combination with the rest of the pipeline state yield a valid state configuration
- All elements of `pGroups` **must** use the same shader stage combinations unless any mesh shader stage is used, then either combination of task and mesh or just mesh shader is valid
- Mesh and regular primitive shading stages cannot be mixed across `pGroups`
- Each element of `pPipelines` **must** have been created with identical state to the pipeline currently created except the state that can be overridden by [VkGraphicsShaderGroupCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsShaderGroupCreateInfoNV.html)
- The [`VkPhysicalDeviceDeviceGeneratedCommandsFeaturesNV`::`deviceGeneratedCommands`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceGeneratedCommandsNV) feature **must** be enabled

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkGraphicsShaderGroupCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsShaderGroupCreateInfoNV.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

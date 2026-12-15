[**VkDrawMeshTasksIndirectCommandEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawMeshTasksIndirectCommandEXT.html) — Structure specifying a mesh tasks draw indirect command

The `VkDrawMeshTasksIndirectCommandEXT` structure is defined as:

```c
// Provided by VK_EXT_mesh_shader
typedef struct VkDrawMeshTasksIndirectCommandEXT {
    uint32_t groupCountX;
    uint32_t groupCountY;
    uint32_t groupCountZ;
} VkDrawMeshTasksIndirectCommandEXT;
```

## Members

- `groupCountX` is the number of local workgroups to dispatch in the X dimension.
- `groupCountY` is the number of local workgroups to dispatch in the Y dimension.
- `groupCountZ` is the number of local workgroups to dispatch in the Z dimension.

## Description

The members of `VkDrawMeshTasksIndirectCommandEXT` have the same meaning as the similarly named parameters of [vkCmdDrawMeshTasksEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksEXT.html).

### Valid Usage

- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) contains a shader using the `TaskEXT` `Execution` `Model`, `groupCountX` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxTaskWorkGroupCount`\[0]
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) contains a shader using the `TaskEXT` `Execution` `Model`, `groupCountY` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxTaskWorkGroupCount`\[1]
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) contains a shader using the `TaskEXT` `Execution` `Model`, `groupCountZ` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxTaskWorkGroupCount`\[2]
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) contains a shader using the `TaskEXT` `Execution` `Model`, the product of `groupCountX`, `groupCountY` and `groupCountZ` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxTaskWorkGroupTotalCount`
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) does not contain a shader using the `TaskEXT` `Execution` `Model`, `groupCountX` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxMeshWorkGroupCount`\[0]
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) does not contain a shader using the `TaskEXT` `Execution` `Model`, `groupCountY` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxMeshWorkGroupCount`\[1]
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) does not contain a shader using the `TaskEXT` `Execution` `Model`, `groupCountZ` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxMeshWorkGroupCount`\[2]
- If the current pipeline bound to [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) does not contain a shader using the `TaskEXT` `Execution` `Model`, the product of `groupCountX`, `groupCountY` and `groupCountZ` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesEXT`::`maxMeshWorkGroupTotalCount`

## See Also

[VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html), [vkCmdDrawMeshTasksIndirectEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectEXT.html)

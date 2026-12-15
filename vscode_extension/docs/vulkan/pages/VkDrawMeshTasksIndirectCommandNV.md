[**VkDrawMeshTasksIndirectCommandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawMeshTasksIndirectCommandNV.html) — Structure specifying a mesh tasks draw indirect command

The `VkDrawMeshTasksIndirectCommandNV` structure is defined as:

```c
// Provided by VK_NV_mesh_shader
typedef struct VkDrawMeshTasksIndirectCommandNV {
    uint32_t taskCount;
    uint32_t firstTask;
} VkDrawMeshTasksIndirectCommandNV;
```

## Members

- `taskCount` is the number of local workgroups to dispatch in the X dimension. Y and Z dimensions are implicitly set to one.
- `firstTask` is the X component of the first workgroup ID.

## Description

The members of `VkDrawMeshTasksIndirectCommandNV` have the same meaning as the similarly named parameters of [vkCmdDrawMeshTasksNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksNV.html).

### Valid Usage

- `taskCount` **must** be less than or equal to `VkPhysicalDeviceMeshShaderPropertiesNV`::`maxDrawMeshTasksCount`

## See Also

[VK\_NV\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_mesh_shader.html), [vkCmdDrawMeshTasksIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectNV.html)

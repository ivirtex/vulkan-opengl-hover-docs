[**VK_NV_mesh_shader**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_mesh_shader.html) — device extension

## Description

This extension provides a new mechanism allowing applications to generate collections of geometric primitives via programmable mesh shading. It is an alternative to the existing programmable primitive shading pipeline, which relied on generating input primitives by a fixed function assembler as well as fixed function vertex fetch.

There are new programmable shader types — the task and mesh shader — to generate these collections to be processed by fixed-function primitive assembly and rasterization logic. When task and mesh shaders are dispatched, they replace the core [pre-rasterization stages](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization), including vertex array attribute fetching, vertex shader processing, tessellation, and geometry shader processing.

This extension also adds support for the following SPIR-V extension in Vulkan:

- [`SPV_NV_mesh_shader`](https://github.khronos.org/SPIRV-Registry/extensions/NV/SPV_NV_mesh_shader.html)

## New Commands

- [vkCmdDrawMeshTasksIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectNV.html)
- [vkCmdDrawMeshTasksNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksNV.html)

If [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2) or [VK\_KHR\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_draw_indirect_count.html) or [VK\_AMD\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_draw_indirect_count.html) is supported:

- [vkCmdDrawMeshTasksIndirectCountNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectCountNV.html)

## New Structures

- [VkDrawMeshTasksIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawMeshTasksIndirectCommandNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMeshShaderFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMeshShaderFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMeshShaderPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMeshShaderPropertiesNV.html)

## New Enum Constants

- `VK_NV_MESH_SHADER_EXTENSION_NAME`
- `VK_NV_MESH_SHADER_SPEC_VERSION`
- Extending [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html):

  - [VK\_PIPELINE\_STAGE\_MESH\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_TASK\_SHADER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- Extending [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html):

  - [VK\_SHADER\_STAGE\_MESH\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_TASK\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MESH\_SHADER\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MESH\_SHADER\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html) is supported:

- Extending [VkIndirectCommandsTokenTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html):

  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_COUNT\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html)
  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html)

## New or Modified Built-In Variables

- [TaskCountNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-taskcount)
- [PrimitiveCountNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-primitivecount)
- [PrimitiveIndicesNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-primitiveindices)
- [ClipDistancePerViewNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-clipdistancepv)
- [CullDistancePerViewNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-culldistancepv)
- [LayerPerViewNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-layerpv)
- [MeshViewCountNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-meshviewcount)
- [MeshViewIndicesNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-meshviewindices)
- (modified)`Position`
- (modified)`PointSize`
- (modified)`ClipDistance`
- (modified)`CullDistance`
- (modified)`PrimitiveId`
- (modified)`Layer`
- (modified)`ViewportIndex`
- (modified)`WorkgroupSize`
- (modified)`WorkgroupId`
- (modified)`LocalInvocationId`
- (modified)`GlobalInvocationId`
- (modified)`LocalInvocationIndex`
- (modified)`DrawIndex`
- (modified)`ViewportMaskNV`
- (modified)`PositionPerViewNV`
- (modified)`ViewportMaskPerViewNV`

## New SPIR-V Capability

- [`MeshShadingNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-MeshShadingNV)

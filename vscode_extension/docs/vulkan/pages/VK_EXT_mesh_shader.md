[**VK_EXT_mesh_shader**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html) — device extension

## Description

This extension provides a new mechanism allowing applications to generate collections of geometric primitives via programmable mesh shading. It is an alternative to the existing programmable primitive shading pipeline, which relied on generating input primitives by a fixed function assembler as well as fixed function vertex fetch.

This extension also adds support for the following SPIR-V extension in Vulkan:

- [`SPV_EXT_mesh_shader`](https://github.khronos.org/SPIRV-Registry/extensions/EXT/SPV_EXT_mesh_shader.html)

## New Commands

- [vkCmdDrawMeshTasksEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksEXT.html)
- [vkCmdDrawMeshTasksIndirectEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectEXT.html)

If [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2) or [VK\_KHR\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_draw_indirect_count.html) or [VK\_AMD\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_draw_indirect_count.html) is supported:

- [vkCmdDrawMeshTasksIndirectCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectCountEXT.html)

## New Structures

- [VkDrawMeshTasksIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawMeshTasksIndirectCommandEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMeshShaderFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMeshShaderFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMeshShaderPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMeshShaderPropertiesEXT.html)

## New Enum Constants

- `VK_EXT_MESH_SHADER_EXTENSION_NAME`
- `VK_EXT_MESH_SHADER_SPEC_VERSION`
- Extending [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html):

  - [VK\_PIPELINE\_STAGE\_MESH\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- Extending [VkQueryPipelineStatisticFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html):

  - [VK\_QUERY\_PIPELINE\_STATISTIC\_MESH\_SHADER\_INVOCATIONS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html)
  - [VK\_QUERY\_PIPELINE\_STATISTIC\_TASK\_SHADER\_INVOCATIONS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html)
- Extending [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html):

  - [VK\_QUERY\_TYPE\_MESH\_PRIMITIVES\_GENERATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- Extending [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html):

  - [VK\_SHADER\_STAGE\_MESH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
  - [VK\_SHADER\_STAGE\_TASK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MESH\_SHADER\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MESH\_SHADER\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html) is supported:

- Extending [VkIndirectCommandsTokenTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html):

  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html)
  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html)

If [VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html) is supported:

- Extending [VkIndirectCommandsTokenTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html):

  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html)

## New or Modified Built-In Variables

- [CullPrimitiveEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-cullprimitive)
- [PrimitivePointIndicesEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-primitivepointindices)
- [PrimitiveLineIndicesEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-primitivelineindices)
- [PrimitiveTriangleIndicesEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-primitivetriangleindices)
- (modified)`Position`
- (modified)`PointSize`
- (modified)`ClipDistance`
- (modified)`CullDistance`
- (modified)`PrimitiveId`
- (modified)`Layer`
- (modified)`ViewportIndex`
- (modified)`NumWorkgroups`
- (modified)`WorkgroupSize`
- (modified)`WorkgroupId`
- (modified)`LocalInvocationId`
- (modified)`GlobalInvocationId`
- (modified)`LocalInvocationIndex`
- (modified)`NumSubgroups`
- (modified)`SubgroupId`
- (modified)`DrawIndex`
- (modified)`PrimitiveShadingRateKHR`
- (modified)`ViewIndex`

## New SPIR-V Capability

- [`MeshShadingEXT`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-MeshShadingEXT)

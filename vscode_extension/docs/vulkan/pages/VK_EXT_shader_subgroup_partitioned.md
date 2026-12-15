[**VK_EXT_shader_subgroup_partitioned**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_subgroup_partitioned.html) — device extension

## Description

This extension enables support for a new class of [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) on [subgroups](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) via the [`GL_NV_shader_subgroup_partitioned`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/nv/GL_NV_shader_subgroup_partitioned.txt) GLSL extension and [`SPV_EXT_shader_subgroup_partitioned`](https://github.khronos.org/SPIRV-Registry/extensions/EXT/SPV_EXT_shader_subgroup_partitioned.html) SPIR-V extension. Support for these new operations is advertised via the [VK\_SUBGROUP\_FEATURE\_PARTITIONED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) bit. Note that there is not a new GLSL extension since `SPV_EXT_shader_subgroup_partitioned` is compatible with `SPV_NV_shader_subgroup_partitioned`, so the `GL_NV_shader_subgroup_partitioned` GLSL extension can still be used.

This extension requires Vulkan 1.1, for general subgroup support.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderSubgroupPartitionedFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSubgroupPartitionedFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_SUBGROUP_PARTITIONED_EXTENSION_NAME`
- `VK_EXT_SHADER_SUBGROUP_PARTITIONED_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SUBGROUP\_PARTITIONED\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubgroupFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html):

  - [VK\_SUBGROUP\_FEATURE\_PARTITIONED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html)

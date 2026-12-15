[**VK_NV_shader_subgroup_partitioned**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shader_subgroup_partitioned.html) — device extension

## Description

This extension enables support for a new class of [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) on [subgroups](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) via the [`GL_NV_shader_subgroup_partitioned`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/nv/GL_NV_shader_subgroup_partitioned.txt) GLSL extension and [`SPV_NV_shader_subgroup_partitioned`](https://github.khronos.org/SPIRV-Registry/extensions/NV/SPV_NV_shader_subgroup_partitioned.html) SPIR-V extension. Support for these new operations is advertised via the [VK\_SUBGROUP\_FEATURE\_PARTITIONED\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) bit.

This extension requires Vulkan 1.1, for general subgroup support.

## Promotion to `VK_EXT_shader_subgroup_partitioned`

All functionality in this extension is included in `VK_EXT_shader_subgroup_partitioned`, with the suffix changed to EXT. The original type, enum, and command names are still available as aliases of the core functionality.

## New Enum Constants

- `VK_NV_SHADER_SUBGROUP_PARTITIONED_EXTENSION_NAME`
- `VK_NV_SHADER_SUBGROUP_PARTITIONED_SPEC_VERSION`
- Extending [VkSubgroupFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html):

  - [VK\_SUBGROUP\_FEATURE\_PARTITIONED\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html)

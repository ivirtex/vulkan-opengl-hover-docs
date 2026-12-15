[**VK_EXT_extended_dynamic_state2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state2.html) — device extension

## Description

This extension adds some more dynamic state to support applications that need to reduce the number of pipeline state objects they compile and bind.

## New Commands

- [vkCmdSetDepthBiasEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBiasEnableEXT.html)
- [vkCmdSetLogicOpEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLogicOpEXT.html)
- [vkCmdSetPatchControlPointsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPatchControlPointsEXT.html)
- [vkCmdSetPrimitiveRestartEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveRestartEnableEXT.html)
- [vkCmdSetRasterizerDiscardEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRasterizerDiscardEnableEXT.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceExtendedDynamicState2FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedDynamicState2FeaturesEXT.html)

## New Enum Constants

- `VK_EXT_EXTENDED_DYNAMIC_STATE_2_EXTENSION_NAME`
- `VK_EXT_EXTENDED_DYNAMIC_STATE_2_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_DEPTH\_BIAS\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_PATCH\_CONTROL\_POINTS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_PRIMITIVE\_RESTART\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_RASTERIZER\_DISCARD\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTENDED\_DYNAMIC\_STATE\_2\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

The dynamic state enumerants [VK\_DYNAMIC\_STATE\_DEPTH\_BIAS\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_PRIMITIVE\_RESTART\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_RASTERIZER\_DISCARD\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html); and the corresponding commands in this extension are included in core Vulkan 1.3, with the EXT suffix omitted. The enumerants and commands for dynamic logic operation and patch control points are not promoted, nor is the feature structure. Extension interfaces that were promoted remain available as aliases of the core functionality.

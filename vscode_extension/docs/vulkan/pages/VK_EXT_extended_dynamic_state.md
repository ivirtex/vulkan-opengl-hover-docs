[**VK_EXT_extended_dynamic_state**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state.html) — device extension

## Description

This extension adds some more dynamic state to support applications that need to reduce the number of pipeline state objects they compile and bind.

## New Commands

- [vkCmdBindVertexBuffers2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers2EXT.html)
- [vkCmdSetCullModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCullModeEXT.html)
- [vkCmdSetDepthBoundsTestEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBoundsTestEnableEXT.html)
- [vkCmdSetDepthCompareOpEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthCompareOpEXT.html)
- [vkCmdSetDepthTestEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthTestEnableEXT.html)
- [vkCmdSetDepthWriteEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthWriteEnableEXT.html)
- [vkCmdSetFrontFaceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFrontFaceEXT.html)
- [vkCmdSetPrimitiveTopologyEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveTopologyEXT.html)
- [vkCmdSetScissorWithCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetScissorWithCountEXT.html)
- [vkCmdSetStencilOpEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOpEXT.html)
- [vkCmdSetStencilTestEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilTestEnableEXT.html)
- [vkCmdSetViewportWithCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportWithCountEXT.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceExtendedDynamicStateFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedDynamicStateFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_EXTENDED_DYNAMIC_STATE_EXTENSION_NAME`
- `VK_EXT_EXTENDED_DYNAMIC_STATE_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_CULL\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_BOUNDS\_TEST\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_COMPARE\_OP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_TEST\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_WRITE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_FRONT\_FACE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_PRIMITIVE\_TOPOLOGY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_SCISSOR\_WITH\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_STENCIL\_OP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_STENCIL\_TEST\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_BINDING\_STRIDE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_VIEWPORT\_WITH\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTENDED\_DYNAMIC\_STATE\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

All dynamic state enumerants and commands in this extension are included in core Vulkan 1.3, with the EXT suffix omitted. The feature structure is not promoted. Extension interfaces that were promoted remain available as aliases of the core functionality.

[**VK_EXT_discard_rectangles**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_discard_rectangles.html) — device extension

## Description

This extension provides additional orthogonally aligned “discard rectangles” specified in framebuffer-space coordinates that restrict rasterization of all points, lines, and triangles.

From zero to an implementation-dependent limit (specified by `maxDiscardRectangles`) number of discard rectangles can be operational at once. When one or more discard rectangles are active, rasterized fragments can either survive if the fragment is within any of the operational discard rectangles ([VK\_DISCARD\_RECTANGLE\_MODE\_INCLUSIVE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) mode) or be rejected if the fragment is within any of the operational discard rectangles ([VK\_DISCARD\_RECTANGLE\_MODE\_EXCLUSIVE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) mode).

These discard rectangles operate orthogonally to the existing scissor test functionality. The discard rectangles can be different for each physical device in a device group by specifying the device mask and setting discard rectangle dynamic state.

Version 2 of this extension introduces new dynamic states [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) and [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and the corresponding functions [vkCmdSetDiscardRectangleEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleEnableEXT.html) and [vkCmdSetDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleModeEXT.html). Applications that use these dynamic states must ensure the implementation advertises at least `specVersion` `2` of this extension.

## New Commands

- [vkCmdSetDiscardRectangleEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleEXT.html)
- [vkCmdSetDiscardRectangleEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleEnableEXT.html)
- [vkCmdSetDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleModeEXT.html)

## New Structures

- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html):

  - [VkPipelineDiscardRectangleStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateInfoEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDiscardRectanglePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDiscardRectanglePropertiesEXT.html)

## New Enums

- [VkDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html)

## New Bitmasks

- [VkPipelineDiscardRectangleStateCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateFlagsEXT.html)

## New Enum Constants

- `VK_EXT_DISCARD_RECTANGLES_EXTENSION_NAME`
- `VK_EXT_DISCARD_RECTANGLES_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DISCARD\_RECTANGLE\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_DISCARD\_RECTANGLE\_STATE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

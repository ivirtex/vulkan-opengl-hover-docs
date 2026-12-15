[**VK_EXT_line_rasterization**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_line_rasterization.html) — device extension

## Description

This extension adds some line rasterization features that are commonly used in CAD applications and supported in other APIs like OpenGL. Bresenham-style line rasterization is supported, smooth rectangular lines (coverage to alpha) are supported, and stippled lines are supported for all three line rasterization modes.

## Promotion to `VK_KHR_line_rasterization`

All functionality in this extension is included in `VK_KHR_line_rasterization`, with the suffix changed to KHR. The original enum names are still available as aliases of the KHR functionality.

## New Commands

- [vkCmdSetLineStippleEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLineStippleEXT.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceLineRasterizationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceLineRasterizationPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationPropertiesEXT.html)
- Extending [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html):

  - [VkPipelineRasterizationLineStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfoEXT.html)

## New Enums

- [VkLineRasterizationModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)

## New Enum Constants

- `VK_EXT_LINE_RASTERIZATION_EXTENSION_NAME`
- `VK_EXT_LINE_RASTERIZATION_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_LINE\_STIPPLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkLineRasterizationMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationMode.html):

  - [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
  - [VK\_LINE\_RASTERIZATION\_MODE\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
  - [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
  - [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINE\_RASTERIZATION\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINE\_RASTERIZATION\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_RASTERIZATION\_LINE\_STATE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

[**VK_ARM_data_graph_instruction_set_tosa**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_instruction_set_tosa.html) — device extension

## Description

This extensions adds support for the `TOSA.001000.1` extended instruction set for use in data graphs as defined by [VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html). It also adds detailed queries to report the TOSA profiles, levels, and extensions that are supported along with the quality of the implementation (e.g. accelerated, experimental, deprecated, etc).

## New Commands

- [vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM.html)

## New Structures

- [VkDataGraphTOSANameQualityARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSANameQualityARM.html)
- [VkQueueFamilyDataGraphTOSAPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphTOSAPropertiesARM.html)

## New Enums

- [VkDataGraphTOSALevelARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSALevelARM.html)
- [VkDataGraphTOSAQualityFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagBitsARM.html)

## New Bitmasks

- [VkDataGraphTOSAQualityFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphTOSAQualityFlagsARM.html)

## New Enum Constants

- `VK_ARM_DATA_GRAPH_INSTRUCTION_SET_TOSA_EXTENSION_NAME`
- `VK_ARM_DATA_GRAPH_INSTRUCTION_SET_TOSA_SPEC_VERSION`
- [VK\_MAX\_DATA\_GRAPH\_TOSA\_NAME\_SIZE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DATA_GRAPH_TOSA_NAME_SIZE_ARM.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_DATA\_GRAPH\_TOSA\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

None.

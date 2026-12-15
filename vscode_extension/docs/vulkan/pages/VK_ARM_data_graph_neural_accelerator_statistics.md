[**VK_ARM_data_graph_neural_accelerator_statistics**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_neural_accelerator_statistics.html) — device extension

## Description

This extension adds support for getting data graph execution statistics for Arm neural accelerators.

## New Structures

- Extending [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html):

  - [VkDataGraphPipelineNeuralStatisticsCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNeuralStatisticsCreateInfoARM.html)
- Extending [VkDataGraphPipelineSessionCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateInfoARM.html):

  - [VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDataGraphNeuralAcceleratorStatisticsFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphNeuralAcceleratorStatisticsFeaturesARM.html)

## New Enums

- [VkNeuralAcceleratorStatisticsModeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html)

## New Enum Constants

- `VK_ARM_DATA_GRAPH_NEURAL_ACCELERATOR_STATISTICS_EXTENSION_NAME`
- `VK_ARM_DATA_GRAPH_NEURAL_ACCELERATOR_STATISTICS_SPEC_VERSION`
- Extending [VkDataGraphPipelinePropertyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html):

  - [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_NEURAL\_ACCELERATOR\_DEBUG\_DATABASE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_NEURAL\_ACCELERATOR\_STATISTICS\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html)
- Extending [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html):

  - [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_NEURAL\_ACCELERATOR\_STATISTICS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_NEURAL\_STATISTICS\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_NEURAL\_STATISTICS\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_NEURAL\_ACCELERATOR\_STATISTICS\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

None.

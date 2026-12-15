[**VK_ARM_data_graph_optical_flow**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html) — device extension

## Description

This extension allows applications to estimate the 2D displacement of pixels between two images.

## New Commands

- [vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphEngineOperationPropertiesARM.html)
- [vkGetPhysicalDeviceQueueFamilyDataGraphOpticalFlowImageFormatsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphOpticalFlowImageFormatsARM.html)

## New Structures

- [VkDataGraphOpticalFlowImageFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatPropertiesARM.html)
- [VkDataGraphPipelineSingleNodeConnectionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html)
- [VkQueueFamilyDataGraphOpticalFlowPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphOpticalFlowPropertiesARM.html)
- Extending [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html):

  - [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html)
  - [VkDataGraphPipelineSingleNodeCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeCreateInfoARM.html)
- Extending [VkDataGraphPipelineDispatchInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineDispatchInfoARM.html):

  - [VkDataGraphPipelineOpticalFlowDispatchInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowDispatchInfoARM.html)
- Extending [VkDataGraphPipelineResourceInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoARM.html):

  - [VkDataGraphPipelineResourceInfoImageLayoutARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoImageLayoutARM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDataGraphOpticalFlowFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOpticalFlowFeaturesARM.html)
- Extending [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkDataGraphOpticalFlowImageFormatInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageFormatInfoARM.html)

## New Enums

- [VkDataGraphOpticalFlowCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagBitsARM.html)
- [VkDataGraphOpticalFlowExecuteFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagBitsARM.html)
- [VkDataGraphOpticalFlowGridSizeFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagBitsARM.html)
- [VkDataGraphOpticalFlowImageUsageFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagBitsARM.html)
- [VkDataGraphOpticalFlowPerformanceLevelARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html)
- [VkDataGraphPipelineNodeConnectionTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
- [VkDataGraphPipelineNodeTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html)

## New Bitmasks

- [VkDataGraphOpticalFlowCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagsARM.html)
- [VkDataGraphOpticalFlowExecuteFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowExecuteFlagsARM.html)
- [VkDataGraphOpticalFlowGridSizeFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagsARM.html)
- [VkDataGraphOpticalFlowImageUsageFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowImageUsageFlagsARM.html)

## New Enum Constants

- `VK_ARM_DATA_GRAPH_OPTICAL_FLOW_EXTENSION_NAME`
- `VK_ARM_DATA_GRAPH_OPTICAL_FLOW_SPEC_VERSION`
- Extending [VkDataGraphPipelineNodeConnectionTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html):

  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_COST\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_FLOW\_VECTOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_HINT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_INPUT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_REFERENCE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
- Extending [VkDataGraphPipelineNodeTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html):

  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_TYPE\_OPTICAL\_FLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html)
- Extending [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html):

  - [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_OPTICAL\_FLOW\_CACHE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html)
- Extending [VkDataGraphPipelineSessionCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagBitsARM.html):

  - [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_CREATE\_OPTICAL\_FLOW\_CACHE\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagBitsARM.html)
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_DATA\_GRAPH\_OPTICAL\_FLOW\_COST\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_DATA\_GRAPH\_OPTICAL\_FLOW\_VECTOR\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkPhysicalDeviceDataGraphOperationTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html):

  - [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_OPTICAL\_FLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_FORMAT\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_OPTICAL\_FLOW\_IMAGE\_FORMAT\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_OPTICAL\_FLOW\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_OPTICAL\_FLOW\_DISPATCH\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_RESOURCE\_INFO\_IMAGE\_LAYOUT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SINGLE\_NODE\_CONNECTION\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SINGLE\_NODE\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPTICAL\_FLOW\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_DATA\_GRAPH\_OPTICAL\_FLOW\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

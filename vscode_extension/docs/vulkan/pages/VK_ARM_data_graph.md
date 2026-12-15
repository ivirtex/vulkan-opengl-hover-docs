[**VK_ARM_data_graph**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html) — device extension

## Description

This extension adds support for a new type of pipeline, data graph pipelines, that provide an encapsulation construct for computational graphs operating on full resources (e.g. ML/AI graphs, image processing pipelines, etc). This extension only supports tensor resources and does not define any operations that can be used within those graphs. These operations will be defined by separate extensions.

## New Object Types

- [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html)

## New Commands

- [vkBindDataGraphPipelineSessionMemoryARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindDataGraphPipelineSessionMemoryARM.html)
- [vkCmdDispatchDataGraphARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html)
- [vkCreateDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDataGraphPipelineSessionARM.html)
- [vkCreateDataGraphPipelinesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDataGraphPipelinesARM.html)
- [vkDestroyDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDataGraphPipelineSessionARM.html)
- [vkGetDataGraphPipelineAvailablePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineAvailablePropertiesARM.html)
- [vkGetDataGraphPipelinePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelinePropertiesARM.html)
- [vkGetDataGraphPipelineSessionBindPointRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineSessionBindPointRequirementsARM.html)
- [vkGetDataGraphPipelineSessionMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineSessionMemoryRequirementsARM.html)
- [vkGetPhysicalDeviceQueueFamilyDataGraphProcessingEnginePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphProcessingEnginePropertiesARM.html)
- [vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html)

## New Structures

- [VkBindDataGraphPipelineSessionMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDataGraphPipelineSessionMemoryInfoARM.html)
- [VkDataGraphPipelineConstantARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantARM.html)
- [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html)
- [VkDataGraphPipelineDispatchInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineDispatchInfoARM.html)
- [VkDataGraphPipelineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineInfoARM.html)
- [VkDataGraphPipelinePropertyQueryResultARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyQueryResultARM.html)
- [VkDataGraphPipelineResourceInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoARM.html)
- [VkDataGraphPipelineSessionBindPointRequirementARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementARM.html)
- [VkDataGraphPipelineSessionBindPointRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementsInfoARM.html)
- [VkDataGraphPipelineSessionCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateInfoARM.html)
- [VkDataGraphPipelineSessionMemoryRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionMemoryRequirementsInfoARM.html)
- [VkPhysicalDeviceDataGraphOperationSupportARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationSupportARM.html)
- [VkPhysicalDeviceDataGraphProcessingEngineARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html)
- [VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM.html)
- [VkQueueFamilyDataGraphProcessingEnginePropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphProcessingEnginePropertiesARM.html)
- [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)
- Extending [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html):

  - [VkDataGraphPipelineCompilerControlCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCompilerControlCreateInfoARM.html)
  - [VkDataGraphPipelineIdentifierCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineIdentifierCreateInfoARM.html)
  - [VkDataGraphPipelineShaderModuleCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineShaderModuleCreateInfoARM.html)
- Extending [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html), [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html), [VkCommandPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateInfo.html):

  - [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDataGraphFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphFeaturesARM.html)

If [VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html) is supported:

- Extending [VkDataGraphPipelineConstantARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantARM.html):

  - [VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantTensorSemiStructuredSparsityInfoARM.html)

## New Enums

- [VkDataGraphPipelineDispatchFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineDispatchFlagBitsARM.html)
- [VkDataGraphPipelinePropertyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelinePropertyARM.html)
- [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html)
- [VkDataGraphPipelineSessionBindPointTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointTypeARM.html)
- [VkDataGraphPipelineSessionCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagBitsARM.html)
- [VkPhysicalDeviceDataGraphOperationTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html)
- [VkPhysicalDeviceDataGraphProcessingEngineTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html)

## New Bitmasks

- [VkDataGraphPipelineDispatchFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineDispatchFlagsARM.html)
- [VkDataGraphPipelineSessionCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagsARM.html)

## New Enum Constants

- `VK_ARM_DATA_GRAPH_EXTENSION_NAME`
- `VK_ARM_DATA_GRAPH_SPEC_VERSION`
- [VK\_MAX\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_SET\_NAME\_SIZE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_PHYSICAL_DEVICE_DATA_GRAPH_OPERATION_SET_NAME_SIZE_ARM.html)
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_DATA\_GRAPH\_READ\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_DATA\_GRAPH\_WRITE\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html):

  - [VK\_BUFFER\_USAGE\_2\_DATA\_GRAPH\_FOREIGN\_DESCRIPTOR\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_TENSOR\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html):

  - [VK\_PIPELINE\_BIND\_POINT\_DATA\_GRAPH\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkQueueFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html):

  - [VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_DATA\_GRAPH\_PIPELINE\_SESSION\_MEMORY\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_COMPILER\_CONTROL\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_CONSTANT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_DISPATCH\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_IDENTIFIER\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_PROPERTY\_QUERY\_RESULT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_RESOURCE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_REQUIREMENTS\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_BIND\_POINT\_REQUIREMENT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_MEMORY\_REQUIREMENTS\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_SHADER\_MODULE\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_QUEUE\_FAMILY\_DATA\_GRAPH\_PROCESSING\_ENGINE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_DATA\_GRAPH\_PROCESSING\_ENGINE\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_DATA\_GRAPH\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkTensorUsageFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html):

  - [VK\_TENSOR\_USAGE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html)

If [VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_CONSTANT\_TENSOR\_SEMI\_STRUCTURED\_SPARSITY\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [GraphARM](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-GraphARM)

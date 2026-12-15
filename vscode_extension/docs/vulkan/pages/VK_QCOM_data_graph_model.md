[**VK_QCOM_data_graph_model**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_data_graph_model.html) — device extension

## Description

This extension supports new [VkPhysicalDeviceDataGraphProcessingEngineTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html), and [VkPhysicalDeviceDataGraphOperationTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) types for data graph pipelines added in `VK_ARM_data_graph`.

A new pipeline cache type is also added to seamlessly import ML models such as ONNX through QNN workflow, and run them on the device or an external compute engine.

## New Structures

- [VkPipelineCacheHeaderVersionDataGraphQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersionDataGraphQCOM.html)
- Extending [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html):

  - [VkDataGraphPipelineBuiltinModelCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineBuiltinModelCreateInfoQCOM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDataGraphModelFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphModelFeaturesQCOM.html)

## New Enums

- [VkDataGraphModelCacheTypeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphModelCacheTypeQCOM.html)

## New Enum Constants

- [VK\_DATA\_GRAPH\_MODEL\_TOOLCHAIN\_VERSION\_LENGTH\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DATA_GRAPH_MODEL_TOOLCHAIN_VERSION_LENGTH_QCOM.html)
- `VK_QCOM_DATA_GRAPH_MODEL_EXTENSION_NAME`
- `VK_QCOM_DATA_GRAPH_MODEL_SPEC_VERSION`
- Extending [VkPhysicalDeviceDataGraphOperationTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html):

  - [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_BUILTIN\_MODEL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html)
  - [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_NEURAL\_MODEL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html)
- Extending [VkPhysicalDeviceDataGraphProcessingEngineTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html):

  - [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_COMPUTE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html)
  - [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_NEURAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html)
- Extending [VkPipelineCacheHeaderVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html):

  - [VK\_PIPELINE\_CACHE\_HEADER\_VERSION\_DATA\_GRAPH\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DATA\_GRAPH\_PIPELINE\_BUILTIN\_MODEL\_CREATE\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_MODEL\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

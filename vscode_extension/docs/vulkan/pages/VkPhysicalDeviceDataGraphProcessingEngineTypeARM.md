[**VkPhysicalDeviceDataGraphProcessingEngineTypeARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) — Enumeration describing data graph processing engines

The defined data graph processing engines are:

```c
// Provided by VK_ARM_data_graph
typedef enum VkPhysicalDeviceDataGraphProcessingEngineTypeARM {
    VK_PHYSICAL_DEVICE_DATA_GRAPH_PROCESSING_ENGINE_TYPE_DEFAULT_ARM = 0,
  // Provided by VK_QCOM_data_graph_model
    VK_PHYSICAL_DEVICE_DATA_GRAPH_PROCESSING_ENGINE_TYPE_NEURAL_QCOM = 1000629000,
  // Provided by VK_QCOM_data_graph_model
    VK_PHYSICAL_DEVICE_DATA_GRAPH_PROCESSING_ENGINE_TYPE_COMPUTE_QCOM = 1000629001,
} VkPhysicalDeviceDataGraphProcessingEngineTypeARM;
```

## Description

- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_DEFAULT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) corresponds to the default data graph processing engine.
- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_NEURAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) specifies an engine that specializes in neural processing.
- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_COMPUTE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) specifies an engine that uses compute processing to execute data graphs.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkPhysicalDeviceDataGraphProcessingEngineARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html), [VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueueFamilyDataGraphProcessingEngineInfoARM.html)

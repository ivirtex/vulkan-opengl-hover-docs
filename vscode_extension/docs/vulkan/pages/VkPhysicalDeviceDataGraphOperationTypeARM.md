[**VkPhysicalDeviceDataGraphOperationTypeARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) — Enumeration describing data graph operations

The defined data graph operations are:

```c
// Provided by VK_ARM_data_graph
typedef enum VkPhysicalDeviceDataGraphOperationTypeARM {
    VK_PHYSICAL_DEVICE_DATA_GRAPH_OPERATION_TYPE_SPIRV_EXTENDED_INSTRUCTION_SET_ARM = 0,
  // Provided by VK_QCOM_data_graph_model
    VK_PHYSICAL_DEVICE_DATA_GRAPH_OPERATION_TYPE_NEURAL_MODEL_QCOM = 1000629000,
  // Provided by VK_QCOM_data_graph_model
    VK_PHYSICAL_DEVICE_DATA_GRAPH_OPERATION_TYPE_BUILTIN_MODEL_QCOM = 1000629001,
  // Provided by VK_ARM_data_graph_optical_flow
    VK_PHYSICAL_DEVICE_DATA_GRAPH_OPERATION_TYPE_OPTICAL_FLOW_ARM = 1000631000,
} VkPhysicalDeviceDataGraphOperationTypeARM;
```

## Description

- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_SPIRV\_EXTENDED\_INSTRUCTION\_SET\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) corresponds to operations provided by a SPIR-V extended instruction set.
- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_NEURAL\_MODEL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) specifies an operation that executes neural models provided by the application.
- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_BUILTIN\_MODEL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) specifies an operation that executes specialized built-in models provided by the implementation.
- [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_OPERATION\_TYPE\_OPTICAL\_FLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) corresponds to fixed-function optical flow as defined by `VK_ARM_data_graph_optical_flow`.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkPhysicalDeviceDataGraphOperationSupportARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationSupportARM.html)

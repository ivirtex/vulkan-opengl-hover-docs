[**VkPhysicalDeviceDataGraphOperationSupportARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationSupportARM.html) — Structure describing an operation or set of operations supported by a data graph processing engine

The `VkPhysicalDeviceDataGraphOperationSupportARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkPhysicalDeviceDataGraphOperationSupportARM {
    VkPhysicalDeviceDataGraphOperationTypeARM operationType;
    char name[VK_MAX_PHYSICAL_DEVICE_DATA_GRAPH_OPERATION_SET_NAME_SIZE_ARM];
    uint32_t version;
} VkPhysicalDeviceDataGraphOperationSupportARM;
```

## Members

- `operationType` is a [VkPhysicalDeviceDataGraphOperationTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html) enum specifying the type of the operation whose support is being described.
- `name` is a pointer to a null-terminated UTF-8 string specifying the name of the operation whose support is being described.
- `version` is an integer specifying the version of the operation whose support is being described.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineBuiltinModelCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineBuiltinModelCreateInfoQCOM.html), [VkPhysicalDeviceDataGraphOperationTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationTypeARM.html), [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)

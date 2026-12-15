[**VkDataGraphPipelineBuiltinModelCreateInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineBuiltinModelCreateInfoQCOM.html) — Structure specifying a built-in model for the newly created data graph pipeline

The `VkDataGraphPipelineBuiltinModelCreateInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_data_graph_model
typedef struct VkDataGraphPipelineBuiltinModelCreateInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    const VkPhysicalDeviceDataGraphOperationSupportARM* pOperation;
} VkDataGraphPipelineBuiltinModelCreateInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pOperation` is a [VkPhysicalDeviceDataGraphOperationSupportARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationSupportARM.html) specifying the built-in operation.

## Description

The `pipelineCache` is ignored for the creation of this pipeline.

Applications **can** specify arguments to the built-in operation named in `pOperation` with [VkDataGraphPipelineCompilerControlCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCompilerControlCreateInfoARM.html).

Applications **should** verify that the `pVendorOptions`, `layout`, and other state included with this pipeline creation are compatible with the `pOperation`. Implementations **may** fail if any state is not compatible and return [VK\_PIPELINE\_COMPILE\_REQUIRED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> Built-in models are defined by the provider of the model, therefore Vulkan does not define model compatibility. The application should refer to the provider of the built-in model for guidance on compatibility.

### Valid Usage

- All members of `pOperation` **must** be identical to a [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)::`operation` retrieved from [vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html) with the `physicalDevice` that was used to create `device` and paired in the retrieved results with a [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)::`engine` identical to an element of [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html)::`pProcessingEngines` provided in the `pNext` chain

## See Also

[VK\_QCOM\_data\_graph\_model](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_data_graph_model.html), [VkPhysicalDeviceDataGraphOperationSupportARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphOperationSupportARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

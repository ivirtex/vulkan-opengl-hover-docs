[**VkDataGraphPipelineNeuralStatisticsCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNeuralStatisticsCreateInfoARM.html) — Structure specifying neural statistics parameters of a newly created graph pipeline

The `VkDataGraphPipelineNeuralStatisticsCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_neural_accelerator_statistics
typedef struct VkDataGraphPipelineNeuralStatisticsCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkBool32 allowNeuralStatistics;
} VkDataGraphPipelineNeuralStatisticsCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `allowNeuralStatistics` specifies whether sessions for the newly created pipeline **may** enable neural statistics reporting.

## See Also

[VK\_ARM\_data\_graph\_neural\_accelerator\_statistics](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_neural_accelerator_statistics.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

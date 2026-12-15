[**VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM.html) — Structure specifying neural statistics parameters of a newly created data graph pipeline session

```c
// Provided by VK_ARM_data_graph_neural_accelerator_statistics
typedef struct VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkNeuralAcceleratorStatisticsModeARM mode;
} VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mode` is a [VkNeuralAcceleratorStatisticsModeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html) specifying the neural statistics mode for the session being created.

## See Also

[VK\_ARM\_data\_graph\_neural\_accelerator\_statistics](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_neural_accelerator_statistics.html), [VkNeuralAcceleratorStatisticsModeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

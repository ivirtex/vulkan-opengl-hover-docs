[**VkNeuralAcceleratorStatisticsModeARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html) — Enum specifying the mode of operation for neural accelerator statistics

The available values for [VkNeuralAcceleratorStatisticsModeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html) are:

```c
// Provided by VK_ARM_data_graph_neural_accelerator_statistics
typedef enum VkNeuralAcceleratorStatisticsModeARM {
    VK_NEURAL_ACCELERATOR_STATISTICS_MODE_DISABLED_ARM = 0,
    VK_NEURAL_ACCELERATOR_STATISTICS_MODE_STATISTICS0_ARM = 1,
    VK_NEURAL_ACCELERATOR_STATISTICS_MODE_STATISTICS1_ARM = 2,
} VkNeuralAcceleratorStatisticsModeARM;
```

## Description

- [VK\_NEURAL\_ACCELERATOR\_STATISTICS\_MODE\_DISABLED\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html) specifies that neural accelerator statistics are disabled.
- [VK\_NEURAL\_ACCELERATOR\_STATISTICS\_MODE\_STATISTICS0\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html) specifies the `statistics0` mode of operation.
- [VK\_NEURAL\_ACCELERATOR\_STATISTICS\_MODE\_STATISTICS1\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkNeuralAcceleratorStatisticsModeARM.html) specifies the `statistics1` mode of operation.

## See Also

[VK\_ARM\_data\_graph\_neural\_accelerator\_statistics](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_neural_accelerator_statistics.html), [VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionNeuralStatisticsCreateInfoARM.html)

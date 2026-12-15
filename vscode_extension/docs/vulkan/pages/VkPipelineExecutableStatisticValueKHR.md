[**VkPipelineExecutableStatisticValueKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticValueKHR.html) — A union describing a pipeline executable statistic

The `VkPipelineExecutableStatisticValueKHR` union is defined as:

```c
// Provided by VK_KHR_pipeline_executable_properties
typedef union VkPipelineExecutableStatisticValueKHR {
    VkBool32 b32;
    int64_t i64;
    uint64_t u64;
    double f64;
} VkPipelineExecutableStatisticValueKHR;
```

## Members

- `b32` is the 32-bit boolean value if the [VkPipelineExecutableStatisticFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html) is [VK\_PIPELINE\_EXECUTABLE\_STATISTIC\_FORMAT\_BOOL32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html).
- `i64` is the signed 64-bit integer value if the [VkPipelineExecutableStatisticFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html) is [VK\_PIPELINE\_EXECUTABLE\_STATISTIC\_FORMAT\_INT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html).
- `u64` is the unsigned 64-bit integer value if the [VkPipelineExecutableStatisticFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html) is [VK\_PIPELINE\_EXECUTABLE\_STATISTIC\_FORMAT\_UINT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html).
- `f64` is the 64-bit floating-point value if the [VkPipelineExecutableStatisticFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html) is [VK\_PIPELINE\_EXECUTABLE\_STATISTIC\_FORMAT\_FLOAT64\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticFormatKHR.html).

## See Also

[VK\_KHR\_pipeline\_executable\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_executable_properties.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkPipelineExecutableStatisticKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineExecutableStatisticKHR.html)

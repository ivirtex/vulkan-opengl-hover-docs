[**VkPerfHintTypeQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) — Specifies the performance hint type

Possible values of [VkPerfHintInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintInfoQCOM.html)::`type`, specifying the type of performance hint to apply, are:

```c
// Provided by VK_QCOM_queue_perf_hint
typedef enum VkPerfHintTypeQCOM {
    VK_PERF_HINT_TYPE_DEFAULT_QCOM = 0,
    VK_PERF_HINT_TYPE_FREQUENCY_MIN_QCOM = 1,
    VK_PERF_HINT_TYPE_FREQUENCY_MAX_QCOM = 2,
    VK_PERF_HINT_TYPE_FREQUENCY_SCALED_QCOM = 3,
} VkPerfHintTypeQCOM;
```

## Description

- [VK\_PERF\_HINT\_TYPE\_DEFAULT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) resets the performance hint state back to default for the queue.
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) specifies the queue **should** prioritize power and sets the frequency constraints `fmin` and `fmax` to `Fmin`.
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MAX\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) specifies the queue **should** prioritize performance and sets the frequency constraints `fmin` and `fmax` to `Fmax`.
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) specifies the queue **should** be balanced between performance and power and sets the frequency constraint `fmin` by applying a scale factor to `Fmax`. No constraint is applied to `fmax`.

## See Also

[VK\_QCOM\_queue\_perf\_hint](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_queue_perf_hint.html), [VkPerfHintInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintInfoQCOM.html)

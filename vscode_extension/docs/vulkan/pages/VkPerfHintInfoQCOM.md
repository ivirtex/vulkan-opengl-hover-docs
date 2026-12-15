[**VkPerfHintInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintInfoQCOM.html) — Structure specifying the parameters used for setting a performance hint on a queue

The `VkPerfHintInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_queue_perf_hint
typedef struct VkPerfHintInfoQCOM {
    VkStructureType sType;
    void* pNext;
    VkPerfHintTypeQCOM type;
    uint32_t scale;
} VkPerfHintInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` is a [VkPerfHintTypeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) value indicating the type of performance hint to apply.
- `scale` is a normalized fixed-point scale factor.

## Description

The device has two global frequency constraints, `fmin` and `fmax`, that can be influenced by the [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html), [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MAX\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html), and [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) performance hints. These constraints determine the range of clock frequencies that the platform performance algorithms **may** select from. If no constraints are set, `fmin` and `fmax` are set to the minimum and maximum frequencies the device can support, `Fmin` and `Fmax` respectively.

The `fmin` constraint applied by [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) is calculated with the following:

`f_{min} = \lfloor\frac{scale}{100} \times F_{max}\rfloor`

The implementation rounds `fmin` down to the next available lower frequency the device supports, clamped to `Fmin`.

The global frequency constraints are determined by combining the performance hints from all of the device’s active queues of all processes on the host. Performance hints that influence device frequency are ranked, where a higher ranked hint supersedes all lower ranked hints. These are listed in order of highest rank to lowest:

- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MAX\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html)
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) and `scale` equal to `100`
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) and `scale` equal to `99`
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) and `scale` equal to `98`
- …​
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) and `scale` equal to `0`
- [VK\_PERF\_HINT\_TYPE\_DEFAULT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html)
- [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html)

> This means that [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) only takes effect if all of the device’s other active queues running on the host also have the [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) hint applied.
>
> If any queue is active that never had a performance hint applied and therefore is in the [VK\_PERF\_HINT\_TYPE\_DEFAULT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html) state, it will supersede in setting the constraints over [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_MIN\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html). This is necessary to avoid negatively impacting performance for normal queues while a low power queue is active.

### Valid Usage

- If `type` is not [VK\_PERF\_HINT\_TYPE\_FREQUENCY\_SCALED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html), `scale` **must** equal `0`
- `scale` **must** be less than or equal to `100`

## See Also

[VK\_QCOM\_queue\_perf\_hint](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_queue_perf_hint.html), [VkPerfHintTypeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkQueueSetPerfHintQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSetPerfHintQCOM.html)

[**VkSwapchainTimingPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainTimingPropertiesEXT.html) — Structure containing the RC duration of a display

The `VkSwapchainTimingPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkSwapchainTimingPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint64_t refreshDuration;
    uint64_t refreshInterval;
} VkSwapchainTimingPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `refreshDuration` is zero or an indication of the duration of a refresh cycle.
- `refreshInterval` is zero or a duration in nanoseconds indicating the interval between refresh cycle durations.

## Description

If `refreshDuration` is zero, the presentation engine is not able to determine the duration of the refresh cycle. Similarly, if `refreshInterval` is zero, the presentation engine is not able to determine whether it is operating in VRR mode.

Otherwise, if `refreshInterval` is the same as `refreshDuration`, the presentation engine is operating in FRR mode. In this case, `refreshDuration` is the number of nanoseconds from the start of one refresh cycle to the start of the next refresh cycle.

If `refreshInterval` is `UINT64_MAX`, the presentation engine is operating in VRR mode, and `refreshDuration` is the minimum number of nanoseconds from the start of one refresh cycle to the start of the next refresh cycle.

If `refreshDuration` and `refreshInterval` are not zero, `refreshInterval` is a factor of `refreshDuration`.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetSwapchainTimingPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainTimingPropertiesEXT.html)

[**VkPresentStageTimeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageTimeEXT.html) — Associate a present stage with a timestamp

The `VkPresentStageTimeEXT` structure is defined as:

```c
// Provided by VK_EXT_present_timing
typedef struct VkPresentStageTimeEXT {
    VkPresentStageFlagsEXT stage;
    uint64_t time;
} VkPresentStageTimeEXT;
```

## Members

- `stage` is a [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html) value specifying a present stage.
- `time` is a time in nanoseconds associated with the `stage`.

## See Also

[VK\_EXT\_present\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_timing.html), [VkPastPresentationTimingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPastPresentationTimingEXT.html), [VkPresentStageFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentStageFlagsEXT.html)

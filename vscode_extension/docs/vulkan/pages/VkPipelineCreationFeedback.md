[**VkPipelineCreationFeedback**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedback.html) — Feedback about the creation of a pipeline or pipeline stage

The `VkPipelineCreationFeedback` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkPipelineCreationFeedback {
    VkPipelineCreationFeedbackFlags flags;
    uint64_t duration;
} VkPipelineCreationFeedback;
```

```c
// Provided by VK_EXT_pipeline_creation_feedback
// Equivalent to VkPipelineCreationFeedback
typedef VkPipelineCreationFeedback VkPipelineCreationFeedbackEXT;
```

## Members

- `flags` is a bitmask of [VkPipelineCreationFeedbackFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackFlagBits.html) providing feedback about the creation of a pipeline or of a pipeline stage.
- `duration` is the duration spent creating a pipeline or pipeline stage in nanoseconds.

## Description

If the [VK\_PIPELINE\_CREATION\_FEEDBACK\_VALID\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackFlagBitsEXT.html) is not set in `flags`, an implementation **must** not set any other bits in `flags`, and the values of all other `VkPipelineCreationFeedback` data members are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

## See Also

[VK\_EXT\_pipeline\_creation\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_creation_feedback.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkPipelineCreationFeedbackCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackCreateInfo.html), [VkPipelineCreationFeedbackFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackFlagBits.html), [VkPipelineCreationFeedbackFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackFlags.html)

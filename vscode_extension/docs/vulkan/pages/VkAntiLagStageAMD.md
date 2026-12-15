[**VkAntiLagStageAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html) — Report the application stage

Possible values of [VkAntiLagPresentationInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagPresentationInfoAMD.html)::`stage`, specifying the current application stage, are:

```c
// Provided by VK_AMD_anti_lag
typedef enum VkAntiLagStageAMD {
    VK_ANTI_LAG_STAGE_INPUT_AMD = 0,
    VK_ANTI_LAG_STAGE_PRESENT_AMD = 1,
} VkAntiLagStageAMD;
```

## Description

- [VK\_ANTI\_LAG\_STAGE\_INPUT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html) specifies the stage before processing input.
- [VK\_ANTI\_LAG\_STAGE\_PRESENT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html) specifies the stage before [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html).

## See Also

[VK\_AMD\_anti\_lag](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_anti_lag.html), [VkAntiLagPresentationInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagPresentationInfoAMD.html)

[**VkAntiLagPresentationInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagPresentationInfoAMD.html) — Structure specifying information about stage

The `VkAntiLagPresentationInfoAMD` structure is defined as:

```c
// Provided by VK_AMD_anti_lag
typedef struct VkAntiLagPresentationInfoAMD {
    VkStructureType sType;
    void* pNext;
    VkAntiLagStageAMD stage;
    uint64_t frameIndex;
} VkAntiLagPresentationInfoAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stage` is a [VkAntiLagStageAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html) value specifying the current application stage.
- `frameIndex` is set just before the application processes input data ([VK\_ANTI\_LAG\_STAGE\_INPUT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html)). The same `frameIndex` value **should** be set before the frame with current input data will be presented by [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) ([VK\_ANTI\_LAG\_STAGE\_PRESENT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html)). This **should** be done for each frame.

## Description

This structure specifies information about the presentation stage for which anti-lag parameters are being set.

## See Also

[VK\_AMD\_anti\_lag](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_anti_lag.html), [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html), [VkAntiLagStageAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

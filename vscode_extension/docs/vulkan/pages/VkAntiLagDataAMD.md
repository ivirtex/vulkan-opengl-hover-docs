[**VkAntiLagDataAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html) — Structure specifying the parameters for vkAntiLagUpdateAMD

The `VkAntiLagDataAMD` structure is defined as:

```c
// Provided by VK_AMD_anti_lag
typedef struct VkAntiLagDataAMD {
    VkStructureType sType;
    const void* pNext;
    VkAntiLagModeAMD mode;
    uint32_t maxFPS;
    const VkAntiLagPresentationInfoAMD* pPresentationInfo;
} VkAntiLagDataAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mode` is a [VkAntiLagModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html) value specifying the anti-lag status.
- `maxFPS` is the framerate limit, in frames per second, used by the application. This limit will be imposed if anti-lag is enabled. If the application tries to render faster, the framerate will be reduced to match this limit. A value of 0 will disable the limit.
- `pPresentationInfo` is a pointer to a [VkAntiLagPresentationInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagPresentationInfoAMD.html) structure containing information about the application stage.

## Description

This structure specifies anti-lag parameters.

## See Also

[VK\_AMD\_anti\_lag](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_anti_lag.html), [VkAntiLagModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html), [VkAntiLagPresentationInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagPresentationInfoAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkAntiLagUpdateAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkAntiLagUpdateAMD.html)

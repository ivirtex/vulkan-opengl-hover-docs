[**VkGpaDeviceClockModeInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeInfoAMD.html) — Structure containing returned clock ratios or clock mode to set

The `VkGpaDeviceClockModeInfoAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkGpaDeviceClockModeInfoAMD {
    VkStructureType sType;
    const void* pNext;
    VkGpaDeviceClockModeAMD clockMode;
    float memoryClockRatioToPeak;
    float engineClockRatioToPeak;
} VkGpaDeviceClockModeInfoAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `clockMode` is a enum:VkGpaDeviceClockModeAMD value specifying which clock mode to set, or whether to query the current clocks.
- `memoryClockRatioToPeak` is the returned ratio of the current memory clock to the maximum memory clock, if `clockMode` is [VK\_GPA\_DEVICE\_CLOCK\_MODE\_QUERY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html).
- `engineClockRatioToPeak` is the returned ratio of the current engine clock to the maximum engine clock, if `clockMode` is [VK\_GPA\_DEVICE\_CLOCK\_MODE\_QUERY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html).

## Description

If `clockMode` is [VK\_GPA\_DEVICE\_CLOCK\_MODE\_QUERY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html), `memoryClockRatioToPeak` and `engineClockRatioToPeak` are filled with the ratios of their current values to their maximums respectively, otherwise they are left unchanged.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaDeviceClockModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkSetGpaDeviceClockModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetGpaDeviceClockModeAMD.html)

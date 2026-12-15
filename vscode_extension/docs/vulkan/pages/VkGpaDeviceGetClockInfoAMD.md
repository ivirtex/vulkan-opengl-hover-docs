[**VkGpaDeviceGetClockInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceGetClockInfoAMD.html) — Structure containing returned clock ratios or clock mode to set

The `VkGpaDeviceGetClockInfoAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkGpaDeviceGetClockInfoAMD {
    VkStructureType sType;
    void* pNext;
    float memoryClockRatioToPeak;
    float engineClockRatioToPeak;
    uint32_t memoryClockFrequency;
    uint32_t engineClockFrequency;
} VkGpaDeviceGetClockInfoAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memoryClockRatioToPeak` is the returned ratio of the current memory clock to the maximum memory clock.
- `engineClockRatioToPeak` is the returned ratio of the current engine clock to the maximum engine clock.
- `memoryClockFrequency` is the current memory clock frequency in MHz.
- `engineClockFrequency` is the current engine clock frequency in MHz.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetGpaDeviceClockInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGpaDeviceClockInfoAMD.html)

[**VkOpticalFlowExecuteInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteInfoNV.html) — Structure specifying parameters of an optical flow vector calculation

The [VkOpticalFlowExecuteInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_optical_flow
typedef struct VkOpticalFlowExecuteInfoNV {
    VkStructureType sType;
    void* pNext;
    VkOpticalFlowExecuteFlagsNV flags;
    uint32_t regionCount;
    const VkRect2D* pRegions;
} VkOpticalFlowExecuteInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` are the [VkOpticalFlowExecuteFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteFlagsNV.html) used for this command.
- `regionCount` is the number of regions of interest specified in `pRegions`.
- `pRegions` is a pointer to `regionCount` `VkRect2D` regions of interest.

### Valid Usage

- `regionCount` **must** be 0 if [VK\_OPTICAL\_FLOW\_SESSION\_CREATE\_ALLOW\_REGIONS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagBitsNV.html) was not set for `VkOpticalFlowSessionNV` on which this command is operating

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkOpticalFlowExecuteFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteFlagsNV.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdOpticalFlowExecuteNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdOpticalFlowExecuteNV.html)

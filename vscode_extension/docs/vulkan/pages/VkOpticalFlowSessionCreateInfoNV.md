[**VkOpticalFlowSessionCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html) — Structure specifying parameters of a newly created optical flow session

The [VkOpticalFlowSessionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_optical_flow
typedef struct VkOpticalFlowSessionCreateInfoNV {
    VkStructureType sType;
    void* pNext;
    uint32_t width;
    uint32_t height;
    VkFormat imageFormat;
    VkFormat flowVectorFormat;
    VkFormat costFormat;
    VkOpticalFlowGridSizeFlagsNV outputGridSize;
    VkOpticalFlowGridSizeFlagsNV hintGridSize;
    VkOpticalFlowPerformanceLevelNV performanceLevel;
    VkOpticalFlowSessionCreateFlagsNV flags;
} VkOpticalFlowSessionCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `width` is the width in pixels of the input or reference frame to be bound to this optical flow session.
- `height` is the height in pixels of the input or reference frame to be bound to this optical flow session.
- `imageFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the input and reference frame to be bound to this optical flow session.
- `flowVectorFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the flow vector maps (output or hint) to be bound to this optical flow session.
- `costFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the cost maps to be bound to this optical flow session.
- `outputGridSize` is exactly one bit of [VkOpticalFlowGridSizeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagsNV.html) specifying the grid size of the output flow and cost maps to be bound to this optical flow session. The size of the output flow and cost maps is determined by `VkOpticalFlowSessionCreateInfoNV`::`width` and `VkOpticalFlowSessionCreateInfoNV`::`height` divided by `VkOpticalFlowSessionCreateInfoNV`::`outputGridSize`.
- `hintGridSize` is exactly one bit of [VkOpticalFlowGridSizeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagsNV.html) specifying the grid size of the hint flow vector maps to be bound to this optical flow session. The size of the hint maps is determined by `VkOpticalFlowSessionCreateInfoNV`::`width` and `VkOpticalFlowSessionCreateInfoNV`::`height` divided by `VkOpticalFlowSessionCreateInfoNV`::`hintGridSize`.
- `performanceLevel` is the [VkOpticalFlowPerformanceLevelNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowPerformanceLevelNV.html) used for this optical flow session.
- `flags` are the [VkOpticalFlowSessionCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagsNV.html) used for this optical flow session.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateInfoNV.html#_description)

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkOpticalFlowGridSizeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowGridSizeFlagsNV.html), [VkOpticalFlowPerformanceLevelNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowPerformanceLevelNV.html), [VkOpticalFlowSessionCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionCreateFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateOpticalFlowSessionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateOpticalFlowSessionNV.html)

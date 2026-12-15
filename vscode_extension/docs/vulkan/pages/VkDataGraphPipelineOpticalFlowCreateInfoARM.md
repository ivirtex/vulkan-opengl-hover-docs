[**VkDataGraphPipelineOpticalFlowCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html) — Structure specifying the parameters of a newly-created optical flow graph pipeline

The `VkDataGraphPipelineOpticalFlowCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef struct VkDataGraphPipelineOpticalFlowCreateInfoARM {
    VkStructureType sType;
    void* pNext;
    uint32_t width;
    uint32_t height;
    VkFormat imageFormat;
    VkFormat flowVectorFormat;
    VkFormat costFormat;
    VkDataGraphOpticalFlowGridSizeFlagsARM outputGridSize;
    VkDataGraphOpticalFlowGridSizeFlagsARM hintGridSize;
    VkDataGraphOpticalFlowPerformanceLevelARM performanceLevel;
    VkDataGraphOpticalFlowCreateFlagsARM flags;
} VkDataGraphPipelineOpticalFlowCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `width` is the width in pixels of the input or reference image to be bound to this optical flow pipeline.
- `height` is the height in pixels of the input or reference image to be bound to this optical flow pipeline.
- `imageFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the input and reference image to be bound to this optical flow pipeline.
- `flowVectorFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the flow vector maps (output or hint) to be bound to this optical flow pipeline.
- `costFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of the cost maps to be bound to this optical flow pipeline.
- `outputGridSize` is exactly one bit of [VkDataGraphOpticalFlowGridSizeFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagsARM.html) specifying the grid size of the output flow and cost maps to be bound to this optical flow pipeline. The size of the output flow and cost maps is a function of the input image dimensions and `outputGridSize` and is calculated as follows:\
  OutputWidth = ⌈ `width` / OutputGridWidth ⌉\
  OutputHeight = ⌈ `height` / OutputGridHeight ⌉\
  where OutputGridWidth and OutputGridHeight are determined by `outputGridSize`.
- `hintGridSize` is exactly one bit of [VkDataGraphOpticalFlowGridSizeFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagsARM.html) specifying the grid size of the hint flow vector map to be bound to this optical flow pipeline. The size of the hint maps is a function of the input image dimensions and `hintGridSize` and is calculated as follows:\
  HintWidth = ⌈ `width` / HintGridWidth ⌉\
  HintHeight = ⌈ `height` / HintGridHeight ⌉\
  where HintGridWidth and HintGridHeight are determined by `hintGridSize`.
- `performanceLevel` is the [VkDataGraphOpticalFlowPerformanceLevelARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html) used for this optical flow pipeline.
- `flags` are the [VkDataGraphOpticalFlowCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagsARM.html) used for this optical flow pipeline.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html#_description)

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphOpticalFlowCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowCreateFlagsARM.html), [VkDataGraphOpticalFlowGridSizeFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowGridSizeFlagsARM.html), [VkDataGraphOpticalFlowPerformanceLevelARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphOpticalFlowPerformanceLevelARM.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

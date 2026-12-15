[**VkPipelineDiscardRectangleStateCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateInfoEXT.html) — Structure specifying discard rectangle

The `VkPipelineDiscardRectangleStateCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_discard_rectangles
typedef struct VkPipelineDiscardRectangleStateCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkPipelineDiscardRectangleStateCreateFlagsEXT flags;
    VkDiscardRectangleModeEXT discardRectangleMode;
    uint32_t discardRectangleCount;
    const VkRect2D* pDiscardRectangles;
} VkPipelineDiscardRectangleStateCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `discardRectangleMode` is a [VkDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html) value determining whether the discard rectangle test is inclusive or exclusive.
- `discardRectangleCount` is the number of discard rectangles to use.
- `pDiscardRectangles` is a pointer to an array of [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) structures defining discard rectangles.

## Description

If the [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state is enabled for a pipeline, the `pDiscardRectangles` member is ignored. If the [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state is not enabled for the pipeline the presence of this structure in the [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html) chain, and a `discardRectangleCount` greater than zero, implicitly enables discard rectangles in the pipeline, otherwise discard rectangles **must** be enabled or disabled by [vkCmdSetDiscardRectangleEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleEnableEXT.html). If the [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state is enabled for the pipeline, the `discardRectangleMode` member is ignored, and the discard rectangle mode **must** be set by [vkCmdSetDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDiscardRectangleModeEXT.html).

When this structure is included in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), it defines parameters of the discard rectangle test. If the [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state is not enabled, and this structure is not included in the `pNext` chain, it is equivalent to specifying this structure with a `discardRectangleCount` of `0`. If all [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states are enabled, the application **can** omit this structure from the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html) and still use discard rectangles by setting all state dynamically. In this case `vkCmdSetDiscardRectangleEXT` **must** be called to set the discard rectangle for all indices \[0, `maxDiscardRectangles`) before drawing with discard rectangles enabled. Individual discard rectangles **can** be made ineffective by setting their [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html)::`extent.width` and [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html)::`extent.height` to zero.

### Valid Usage

- `discardRectangleCount` **must** be less than or equal to `VkPhysicalDeviceDiscardRectanglePropertiesEXT`::`maxDiscardRectangles`

## See Also

[VK\_EXT\_discard\_rectangles](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_discard_rectangles.html), [VkDiscardRectangleModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDiscardRectangleModeEXT.html), [VkPipelineDiscardRectangleStateCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateFlagsEXT.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

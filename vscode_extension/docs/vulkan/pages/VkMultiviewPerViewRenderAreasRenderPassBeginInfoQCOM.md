[**VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM.html) — Set the multiview per view render areas for a render pass instance

If a render pass instance enables multiview and if the [`multiviewPerViewRenderAreas`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiviewPerViewRenderAreas) feature is enabled, the `VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM` structure **can** be included in the `pNext` chain of [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)

The `VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_multiview_per_view_render_areas
typedef struct VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    uint32_t perViewRenderAreaCount;
    const VkRect2D* pPerViewRenderAreas;
} VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `perViewRenderAreaCount` is the number of elements in the `pPerViewRenderAreas` array.
- `pPerViewRenderAreas` is a pointer to an array of [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html) structures defining the render area for each view.

## Description

If `perViewRenderAreaCount` is not zero, then the elements of `pPerViewRenderAreas` override the value of [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html)::`renderArea` or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`renderArea` and define per-view render areas for the individual views of a multiview render pass. The render area for the view with *view index* `i` is specified by `pPerViewRenderAreas`\[i].

The per-view render areas define per-view regions of attachments that are loaded, stored, and resolved according to the `loadOp`, `storeOp`, and `resolveMode` values of the render pass instance. When per-view render areas are defined, the value of [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html)::`renderArea` or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`renderArea` **must** be a render area that includes the union of all per-view render areas, **may** be used by the implementation for optimizations, but does not affect loads, stores, or resolves.

If this structure is present and if `perViewRenderAreaCount` is not zero, then `perViewRenderAreaCount` **must** be at least one greater than the most significant bit set in any element of [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)::`pViewMasks`. or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`viewMask`

If this structure is not present or if `perViewRenderAreaCount` is zero, [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html)::`renderArea` or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`renderArea` is used for all views.

### Valid Usage

- The `offset.x` member of any element of `pPerViewRenderAreas` **must** be greater than or equal to 0
- The `offset.y` member of any element of `pPerViewRenderAreas` **must** be greater than or equal to 0
- The sum of the `offset.x` and `extent.width` members of any element of `pPerViewRenderAreas` **must** be less than or equal to [`maxFramebufferWidth`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxFramebufferWidth)
- The sum of the `offset.y` and `extent.height` members of any element of `pPerViewRenderAreas` **must** be less than or equal to [`maxFramebufferHeight`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxFramebufferHeight)
- If this structure is in the `pNext` chain of [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) and if the render pass object included an element in [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)::`pViewMasks` that set bit `n`, then `perViewRenderAreaCount` **must** be at least equal to `n+1`
- If this structure is in the `pNext` chain of [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) and if [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`viewMask` set bit `n`, then `perViewRenderAreaCount` **must** be at least equal to `n+1`

## See Also

[VK\_QCOM\_multiview\_per\_view\_render\_areas](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_multiview_per_view_render_areas.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

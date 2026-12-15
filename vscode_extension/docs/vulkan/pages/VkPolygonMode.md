[**VkPolygonMode**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) — Control polygon rasterization mode

Possible values of the [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html)::`polygonMode` property of the currently active pipeline, specifying the method of rasterization for polygons, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkPolygonMode {
    VK_POLYGON_MODE_FILL = 0,
    VK_POLYGON_MODE_LINE = 1,
    VK_POLYGON_MODE_POINT = 2,
  // Provided by VK_NV_fill_rectangle
    VK_POLYGON_MODE_FILL_RECTANGLE_NV = 1000153000,
} VkPolygonMode;
```

## Description

- [VK\_POLYGON\_MODE\_POINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) specifies that polygon vertices are drawn as points.
- [VK\_POLYGON\_MODE\_LINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) specifies that polygon edges are drawn as line segments.
- [VK\_POLYGON\_MODE\_FILL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) specifies that polygons are rendered using the polygon rasterization rules in this section.
- [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) specifies that polygons are rendered using polygon rasterization rules, modified to consider a sample within the primitive if the sample location is inside the axis-aligned bounding box of the triangle after projection. Note that the barycentric weights used in attribute interpolation **can** extend outside the range \[0,1] when these primitives are shaded. Special treatment is given to a sample position on the boundary edge of the bounding box. In such a case, if two rectangles lie on either side of a common edge (with identical endpoints) on which a sample position lies, then exactly one of the triangles **must** produce a fragment that covers that sample during rasterization.

  Polygons rendered in [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) mode **may** be clipped by the frustum or by user clip planes. If clipping is applied, the triangle is culled rather than clipped.

  Area calculation and facingness are determined for [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) mode using the triangle’s vertices.

These modes affect only the final rasterization of polygons: in particular, a polygon’s vertices are shaded and the polygon is clipped and possibly culled before these modes are applied.

If `VkPhysicalDeviceMaintenance5Properties`::`polygonModePointSize` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the point size of the final rasterization of polygons is taken from `PointSize` when [polygon mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-polygonmode) is [VK\_POLYGON\_MODE\_POINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html).

Otherwise, if `VkPhysicalDeviceMaintenance5Properties`::`polygonModePointSize` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the point size of the final rasterization of polygons is 1.0 when [polygon mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-polygonmode) is [VK\_POLYGON\_MODE\_POINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html), [vkCmdSetPolygonModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPolygonModeEXT.html)

[**VkLineRasterizationMode**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationMode.html) — Line rasterization modes

Possible values of [VkPipelineRasterizationLineStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfo.html)::`lineRasterizationMode`, specifying the line rasterization mode, are:

```c
// Provided by VK_VERSION_1_4
typedef enum VkLineRasterizationMode {
    VK_LINE_RASTERIZATION_MODE_DEFAULT = 0,
    VK_LINE_RASTERIZATION_MODE_RECTANGULAR = 1,
    VK_LINE_RASTERIZATION_MODE_BRESENHAM = 2,
    VK_LINE_RASTERIZATION_MODE_RECTANGULAR_SMOOTH = 3,
  // Provided by VK_EXT_line_rasterization
    VK_LINE_RASTERIZATION_MODE_DEFAULT_EXT = VK_LINE_RASTERIZATION_MODE_DEFAULT,
  // Provided by VK_EXT_line_rasterization
    VK_LINE_RASTERIZATION_MODE_RECTANGULAR_EXT = VK_LINE_RASTERIZATION_MODE_RECTANGULAR,
  // Provided by VK_EXT_line_rasterization
    VK_LINE_RASTERIZATION_MODE_BRESENHAM_EXT = VK_LINE_RASTERIZATION_MODE_BRESENHAM,
  // Provided by VK_EXT_line_rasterization
    VK_LINE_RASTERIZATION_MODE_RECTANGULAR_SMOOTH_EXT = VK_LINE_RASTERIZATION_MODE_RECTANGULAR_SMOOTH,
  // Provided by VK_KHR_line_rasterization
    VK_LINE_RASTERIZATION_MODE_DEFAULT_KHR = VK_LINE_RASTERIZATION_MODE_DEFAULT,
  // Provided by VK_KHR_line_rasterization
    VK_LINE_RASTERIZATION_MODE_RECTANGULAR_KHR = VK_LINE_RASTERIZATION_MODE_RECTANGULAR,
  // Provided by VK_KHR_line_rasterization
    VK_LINE_RASTERIZATION_MODE_BRESENHAM_KHR = VK_LINE_RASTERIZATION_MODE_BRESENHAM,
  // Provided by VK_KHR_line_rasterization
    VK_LINE_RASTERIZATION_MODE_RECTANGULAR_SMOOTH_KHR = VK_LINE_RASTERIZATION_MODE_RECTANGULAR_SMOOTH,
} VkLineRasterizationMode;
```

```c
// Provided by VK_KHR_line_rasterization
// Equivalent to VkLineRasterizationMode
typedef VkLineRasterizationMode VkLineRasterizationModeKHR;
```

```c
// Provided by VK_EXT_line_rasterization
// Equivalent to VkLineRasterizationMode
typedef VkLineRasterizationMode VkLineRasterizationModeEXT;
```

## Description

- [VK\_LINE\_RASTERIZATION\_MODE\_DEFAULT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) is equivalent to [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) if [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`strictLines` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), otherwise lines are drawn as non-`strictLines` parallelograms. Both of these modes are defined in [Basic Line Segment Rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-basic).
- [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) specifies lines drawn as if they were rectangles extruded from the line.
- [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) specifies lines drawn by determining which pixel diamonds the line intersects and exits, as defined in [Bresenham Line Segment Rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-bresenham).
- [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) specifies lines drawn as if they were rectangles extruded from the line, with alpha falloff, as defined in [Smooth Lines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-smooth).

## See Also

[VK\_EXT\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_line_rasterization.html), [VK\_KHR\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPipelineRasterizationLineStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfo.html), [vkCmdSetLineRasterizationModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLineRasterizationModeEXT.html)

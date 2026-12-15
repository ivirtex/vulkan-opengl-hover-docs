[**VkPipelineRasterizationLineStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfo.html) — Structure specifying parameters of a newly created pipeline line rasterization state

Line segment rasterization options are controlled by the [VkPipelineRasterizationLineStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfo.html) structure.

The `VkPipelineRasterizationLineStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPipelineRasterizationLineStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkLineRasterizationMode lineRasterizationMode;
    VkBool32 stippledLineEnable;
    uint32_t lineStippleFactor;
    uint16_t lineStipplePattern;
} VkPipelineRasterizationLineStateCreateInfo;
```

```c
// Provided by VK_KHR_line_rasterization
// Equivalent to VkPipelineRasterizationLineStateCreateInfo
typedef VkPipelineRasterizationLineStateCreateInfo VkPipelineRasterizationLineStateCreateInfoKHR;
```

```c
// Provided by VK_EXT_line_rasterization
// Equivalent to VkPipelineRasterizationLineStateCreateInfo
typedef VkPipelineRasterizationLineStateCreateInfo VkPipelineRasterizationLineStateCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `lineRasterizationMode` is a [VkLineRasterizationMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationMode.html) value selecting the style of line rasterization.
- `stippledLineEnable` enables [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple).
- `lineStippleFactor` is the repeat factor used in stippled line rasterization.
- `lineStipplePattern` is the bit pattern used in stippled line rasterization.

## Description

If `stippledLineEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the values of `lineStippleFactor` and `lineStipplePattern` are ignored.

### Valid Usage

- If `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`rectangularLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-rectangularLines) feature **must** be enabled
- If `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`bresenhamLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bresenhamLines) feature **must** be enabled
- If `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`smoothLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-smoothLines) feature **must** be enabled
- If `stippledLineEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`stippledRectangularLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-stippledRectangularLines) feature **must** be enabled
- If `stippledLineEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`stippledBresenhamLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-stippledBresenhamLines) feature **must** be enabled
- If `stippledLineEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`stippledSmoothLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-stippledSmoothLines) feature **must** be enabled
- If `stippledLineEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and `lineRasterizationMode` is [VK\_LINE\_RASTERIZATION\_MODE\_DEFAULT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html), then the [`stippledRectangularLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-stippledRectangularLines) feature **must** be enabled and [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`strictLines` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)

## See Also

[VK\_EXT\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_line_rasterization.html), [VK\_KHR\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkLineRasterizationMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationMode.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

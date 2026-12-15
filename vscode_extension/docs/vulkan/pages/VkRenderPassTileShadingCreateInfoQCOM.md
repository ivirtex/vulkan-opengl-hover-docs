[**VkRenderPassTileShadingCreateInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html) — Structure specifying, tile shading information for a render pass object.

To enable tile shading for a render pass object, add a [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html) to the `pNext` chain of [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html) or [VkRenderPassCreateInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2.html) . To enable tile shading for a dynamic render pass, add a [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html) to the `pNext` chain of [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html). To execute a secondary command buffer within a render pass, add a [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html) to the `pNext` chain of [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) when the secondary command buffer is recorded.

The `VkRenderPassTileShadingCreateInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_shading
typedef struct VkRenderPassTileShadingCreateInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkTileShadingRenderPassFlagsQCOM flags;
    VkExtent2D tileApronSize;
} VkRenderPassTileShadingCreateInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkTileShadingRenderPassFlagBitsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html).
- `tileApronSize` is a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) describing the size of the [tiling apron](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading-aprons) in each dimension.

## Description

If this structure is not present, the render pass will have `flags` set to `0` and `tileApronSize` is set to `(0,0)`.

### Valid Usage

- If the [`tileShading`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShading) feature is not enabled, [VK\_TILE\_SHADING\_RENDER\_PASS\_ENABLE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html) **must** not be included in `flags`
- If [VK\_TILE\_SHADING\_RENDER\_PASS\_ENABLE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html) is not included in `flags` or the [`tileShadingApron`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShadingApron) feature is not enabled, `tileApronSize` **must** be `(0,0)`
- If [VK\_TILE\_SHADING\_RENDER\_PASS\_ENABLE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html) is not included in `flags`, or neither the [tileShadingPerTileDispatch](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShadingPerTileDispatch) nor [tileShadingPerTileDraw](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShadingPerTileDraw) features are enabled, `flags` **must** not include [VK\_TILE\_SHADING\_RENDER\_PASS\_PER\_TILE\_EXECUTION\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html)
- If the [`tileShadingAnisotropicApron`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tileShadingAnisotropicApron) feature is not enabled, `tileApronSize.x` **must** be equal to `tileApronSize.y`
- `tileApronSize.x` **must** be less than or equal to [`maxApronSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxApronSize)
- `tileApronSize.y` **must** be less than or equal to [`maxApronSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxApronSize)

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTileShadingRenderPassFlagsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagsQCOM.html)

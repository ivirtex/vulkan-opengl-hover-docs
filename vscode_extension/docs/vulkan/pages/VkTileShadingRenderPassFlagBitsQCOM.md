[**VkTileShadingRenderPassFlagBitsQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html) — Bitmask specifying flags for tile shading

Bits which **can** be set in [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html)::`flags` describing additional properties of the render pass are:

```c
// Provided by VK_QCOM_tile_shading
typedef enum VkTileShadingRenderPassFlagBitsQCOM {
    VK_TILE_SHADING_RENDER_PASS_ENABLE_BIT_QCOM = 0x00000001,
    VK_TILE_SHADING_RENDER_PASS_PER_TILE_EXECUTION_BIT_QCOM = 0x00000002,
} VkTileShadingRenderPassFlagBitsQCOM;
```

## Description

- [VK\_TILE\_SHADING\_RENDER\_PASS\_ENABLE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html) specifies that the render pass has tile shading enabled.
- [VK\_TILE\_SHADING\_RENDER\_PASS\_PER\_TILE\_EXECUTION\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagBitsQCOM.html) specifies that the secondary command buffer will be executed within a [per-tile execution block](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model).

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkTileShadingRenderPassFlagsQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileShadingRenderPassFlagsQCOM.html)

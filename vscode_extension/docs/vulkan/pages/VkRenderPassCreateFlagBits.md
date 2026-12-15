[**VkRenderPassCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html) — Bitmask specifying additional properties of a render pass

Bits which **can** be set in [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html)::`flags`, describing additional properties of the render pass, are:

> This functionality is superseded by [Vulkan Version 1.2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef enum VkRenderPassCreateFlagBits {
  // Provided by VK_QCOM_render_pass_transform
    VK_RENDER_PASS_CREATE_TRANSFORM_BIT_QCOM = 0x00000002,
  // Provided by VK_VALVE_fragment_density_map_layered
    VK_RENDER_PASS_CREATE_PER_LAYER_FRAGMENT_DENSITY_BIT_VALVE = 0x00000004,
} VkRenderPassCreateFlagBits;
```

## Description

- [VK\_RENDER\_PASS\_CREATE\_TRANSFORM\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html) specifies that the created render pass is compatible with [render pass transform](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vertexpostproc-renderpass-transform).
- [VK\_RENDER\_PASS\_CREATE\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html) specifies that the created render pass is usable with layered fragment density maps.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkRenderPassCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlags.html)

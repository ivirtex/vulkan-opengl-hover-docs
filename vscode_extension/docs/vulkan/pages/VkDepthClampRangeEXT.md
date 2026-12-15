[**VkDepthClampRangeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampRangeEXT.html) — Structure specifying a depth clamp range

The `VkDepthClampRangeEXT` structure is defined as:

```c
// Provided by VK_EXT_depth_clamp_control
typedef struct VkDepthClampRangeEXT {
    float minDepthClamp;
    float maxDepthClamp;
} VkDepthClampRangeEXT;
```

## Members

- `minDepthClamp` sets zmin in the depth clamp range of the viewport.
- `maxDepthClamp` sets zmax in the depth clamp range of the viewport.

### Valid Usage

- `minDepthClamp` **must** be less than or equal to `maxDepthClamp`
- If the `VK_EXT_depth_range_unrestricted` extension is not enabled, `minDepthClamp` **must** be greater than or equal to `0.0`
- If the `VK_EXT_depth_range_unrestricted` extension is not enabled, `maxDepthClamp` **must** be less than or equal to `1.0`

## See Also

[VK\_EXT\_depth\_clamp\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clamp_control.html), [VkPipelineViewportDepthClampControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportDepthClampControlCreateInfoEXT.html), [vkCmdSetDepthClampRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthClampRangeEXT.html)

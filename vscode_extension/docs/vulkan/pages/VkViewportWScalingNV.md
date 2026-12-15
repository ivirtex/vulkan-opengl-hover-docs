[**VkViewportWScalingNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportWScalingNV.html) — Structure specifying a viewport

The `VkViewportWScalingNV` structure is defined as:

```c
// Provided by VK_NV_clip_space_w_scaling
typedef struct VkViewportWScalingNV {
    float xcoeff;
    float ycoeff;
} VkViewportWScalingNV;
```

## Members

- `xcoeff` and `ycoeff` are the viewport’s W scaling factor for x and y respectively.

## See Also

[VK\_NV\_clip\_space\_w\_scaling](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_clip_space_w_scaling.html), [VkPipelineViewportWScalingStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportWScalingStateCreateInfoNV.html), [vkCmdSetViewportWScalingNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportWScalingNV.html)

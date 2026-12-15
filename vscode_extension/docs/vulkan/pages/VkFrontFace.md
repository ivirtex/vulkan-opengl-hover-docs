[**VkFrontFace**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html) — Interpret polygon front-facing orientation

The first step of polygon rasterization is to determine whether the triangle is *back-facing* or *front-facing*. This determination is made based on the sign of the (clipped or unclipped) polygon’s area computed in framebuffer coordinates. One way to compute this area is:

`a = -{1 \over 2}\sum_{i=0}^{n-1} x_f^i y_f^{i \oplus 1} - x_f^{i \oplus 1} y_f^i`

where `x_f^i` and `y_f^i` are the x and y framebuffer coordinates of the ith vertex of the n-vertex polygon (vertices are numbered starting at zero for the purposes of this computation) and i ⊕ 1 is (i + 1) mod n.

The interpretation of the sign of a is determined by the [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html)::`frontFace` property of the currently active pipeline. Possible values are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkFrontFace {
    VK_FRONT_FACE_COUNTER_CLOCKWISE = 0,
    VK_FRONT_FACE_CLOCKWISE = 1,
} VkFrontFace;
```

## Description

- [VK\_FRONT\_FACE\_COUNTER\_CLOCKWISE](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html) specifies that a triangle with positive area is considered front-facing.
- [VK\_FRONT\_FACE\_CLOCKWISE](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html) specifies that a triangle with negative area is considered front-facing.

Any triangle which is not front-facing is back-facing, including zero-area triangles.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html), [vkCmdSetFrontFace](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFrontFace.html), [vkCmdSetFrontFace](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFrontFace.html)

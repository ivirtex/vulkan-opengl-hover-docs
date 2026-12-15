[**vkCmdBlitImage**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage.html) — Copy regions of an image, potentially performing format conversion,

To copy regions of a source image into a destination image, potentially performing format conversion, arbitrary scaling, and filtering, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdBlitImage(
    VkCommandBuffer commandBuffer,
    VkImage srcImage,
    VkImageLayout srcImageLayout,
    VkImage dstImage,
    VkImageLayout dstImageLayout,
    uint32_t regionCount,
    const VkImageBlit* pRegions,
    VkFilter filter);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `srcImage` is the source image.
- `srcImageLayout` is the layout of the source image subresources for the blit.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the blit.
- `regionCount` is the number of regions to blit.
- `pRegions` is a pointer to an array of [VkImageBlit](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit.html) structures specifying the regions to blit.
- `filter` is a [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) specifying the filter to apply if the blits require scaling.

## Description

`vkCmdBlitImage` **must** not be used for multisampled source or destination images. Use [vkCmdResolveImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage.html) for this purpose.

As the sizes of the source and destination extents **can** differ in any dimension, texels in the source extent are scaled and filtered to the destination extent. Scaling occurs via the following operations:

- For each destination texel, the integer coordinate of that texel is converted to an unnormalized texture coordinate, using the effective inverse of the equations described in [unnormalized to integer conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-unnormalized-to-integer):

  ubase = i + ½

  vbase = j + ½

  wbase = k + ½
- These base coordinates are then offset by the first destination offset:

  uoffset = ubase - xdst0

  voffset = vbase - ydst0

  woffset = wbase - zdst0

  aoffset = a - `baseArrayLayer`dst
- The scale is determined from the source and destination regions, and applied to the offset coordinates:

  scaleu = (xsrc1 - xsrc0) / (xdst1 - xdst0)

  scalev = (ysrc1 - ysrc0) / (ydst1 - ydst0)

  scalew = (zsrc1 - zsrc0) / (zdst1 - zdst0)

  uscaled = uoffset × scaleu

  vscaled = voffset × scalev

  wscaled = woffset × scalew
- Finally the source offset is added to the scaled coordinates, to determine the final unnormalized coordinates used to sample from `srcImage`:

  u = uscaled + xsrc0

  v = vscaled + ysrc0

  w = wscaled + zsrc0

  q = `mipLevel`

  a = aoffset + `baseArrayLayer`src

These coordinates are used to sample from the source image, as described in [Image Operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures), with the filter mode equal to that of `filter`, a mipmap mode of [VK\_SAMPLER\_MIPMAP\_MODE\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) and an address mode of [VK\_SAMPLER\_ADDRESS\_MODE\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html). Implementations **must** clamp at the edge of the source image, and **may** additionally clamp to the edge of the source region.

The destination offsets form a box which contains all texels which are written. A component in `dstOffsets`\[1] **can** be smaller than the corresponding component in `dstOffsets`\[0] and forms the same box as swapped `dstOffsets`. A destination texel exists if the half-texel coordinates ubase, vbase and wbase are all contained inside the region.

> Due to allowable rounding errors in the generation of the source texture coordinates, it is not always possible to guarantee exactly which source texels will be sampled for a given blit. As rounding errors are implementation-dependent, the exact results of a blitting operation are also implementation-dependent.
>
> While blitting with equal destination coordinates is not permitted, blitting with source coordinates being equal is. However, the resulting coordinate is integer and will approximately land in-between texels when sampled, which may produce unexpected results. Especially for nearest filtering, allowed imprecision in generation of the source coordinate may end up sampling an unexpected texel due to rounding errors if the coordinate is off by one ULP. Implementations are not required to implement the formula above exactly as written. E.g., varying interpolation in a fragment shader may be used.

Blits are done layer by layer starting with the `baseArrayLayer` member of `srcSubresource` for the source and `dstSubresource` for the destination. `layerCount` layers are blitted to the destination image.

When blitting 3D textures, slices in the destination region bounded by `dstOffsets`\[0].z and `dstOffsets`\[1].z are sampled from slices in the source region bounded by `srcOffsets`\[0].z and `srcOffsets`\[1].z. If the `filter` parameter is [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) then the value sampled from the source image is taken by doing linear filtering using the interpolated **z** coordinate represented by **w** in the previous equations. If the `filter` parameter is [VK\_FILTER\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) then the value sampled from the source image is taken from the single nearest slice, with an implementation-dependent arithmetic rounding mode.

The following filtering and conversion rules apply:

- Integer formats **can** only be converted to other integer formats with the same signedness.
- No format conversion is supported between depth/stencil images. The formats **must** match.
- Format conversions on unorm, snorm, scaled and packed float formats of the copied aspect of the image are performed by first converting the pixels to float values.
- For sRGB source formats, nonlinear RGB values are converted to linear representation prior to filtering.
- After filtering, the float values are first clamped and then cast to the destination image format. In case of sRGB destination format, linear RGB values are converted to nonlinear representation before writing the pixel to the image.

Signed and unsigned integers are converted by first clamping to the representable range of the destination format, then casting the value.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdBlitImage is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageBlit](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

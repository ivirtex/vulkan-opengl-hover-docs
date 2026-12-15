[**vkCmdCopyImage**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage.html) — Copy data between images

To copy data between image objects, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdCopyImage(
    VkCommandBuffer commandBuffer,
    VkImage srcImage,
    VkImageLayout srcImageLayout,
    VkImage dstImage,
    VkImageLayout dstImageLayout,
    uint32_t regionCount,
    const VkImageCopy* pRegions);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `srcImage` is the source image.
- `srcImageLayout` is the current layout of the source image subresource.
- `dstImage` is the destination image.
- `dstImageLayout` is the current layout of the destination image subresource.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkImageCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy.html) structures specifying the regions to copy.

## Description

Each source region specified by `pRegions` is copied from the source image to the destination region of the destination image.

If any region accesses a depth aspect in `dstImage` and the `VK_EXT_depth_range_unrestricted` extension is not enabled, values copied from `srcImage` outside of the range \[0,1] will be written as [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) to the destination image.

Copy regions for each image **must** be aligned to a multiple of the texel block extent in each dimension, except at the edges of the image, where region extents **must** match the edge of the image.

The texels in the images are accessed as follows.

Texels at each coordinate (x,y,z,layer) in an image subresource are accessed, where:

x is in the range [offset.x, offset.x + extent.width),

y is in the range [offset.y, offset.y + extent.height),

z is in the range [offset.z, offset.z + extent.depth),

layer is in the range [subresource.baseArrayLayer, subresource.baseArrayLayer + subresource.layerCount)

where for `srcImage`, *offset*, *extent*, and *subresource* are `srcOffset`, `extent`, and `srcSubresource` for each region, respectively.

For `dstImage`, *offset*, *extent*, and *subresource* are `dstOffset`, `extent`, and `dstSubresource` for each region, respectively, where `dstOffset` and `extent` are first [size-adjusted](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-size-compatibility) if the format of the destination image has a different [block extent](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility-classes) than the format of the source image (e.g. one is a compressed format).

[Multi-planar images](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar) **can** only be copied on a per-plane basis, and the subresources used in each region when copying to or from such images **must** specify only one plane, though different regions **can** specify different planes. When copying planes of multi-planar images, the format considered is the [compatible format for that plane](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatible-planes), rather than the format of the multi-planar image. For an image with one of the [formats that require a sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-requiring-sampler-ycbcr-conversion) and more than one mip level, the dimensions of a copied subresource are the dimensions of the selected mip level, or of the selected plane at that level for a multi-planar image, as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-mip-level-sizing-ycbcr).

> A selected plane of any mip level, including a level whose extent differs from the conventional mip level extent, **can** be copied to or from a selected mip level of a single-plane image with a format compatible with that plane, subject to the copy command’s existing requirements. The copy extent is measured in texels of the plane’s compatible format. A selected mip level of an image with a single-plane format, such as [VK\_FORMAT\_G8B8G8R8\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), **can** likewise be copied to or from a selected mip level of an image with a [size-compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-size-compatibility) format, such as [VK\_FORMAT\_R8G8B8A8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), with the extent size-adjusted as described above. The selected source and destination levels need not have the same index, and copying a whole level or plane requires both selected subresources to be large enough for the copy extent. Such a copy does not require an image view or any of the [Y′CBCR mipmap properties](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-ycbcr-mipmap-properties).

Image data **can** be copied between images with different image types. If one image is [VK\_IMAGE\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) and the other image is [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) with multiple layers, then each slice is copied to or from a different layer; `depth` slices in the 3D image correspond to `layerCount` layers in the 2D image, with an effective `depth` of `1` used for the 2D image. If the [`maintenance5`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance5) feature is enabled, all other combinations are allowed and function as if 1D images are 2D images with a height of 1. Otherwise, other combinations of image types are disallowed.

The memory locations accessed by the source and destination images overlap if they [alias each other](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-memory-aliasing), both `srcSubresource` and `dstSubresource` overlap the aliased range, and any of the following are true:

- Their contents are not able to be interpreted in consistent ways
- If the aliased regions are *host-accessible*, their accessed regions defined above overlap, where the memory locations accessed by the texels of a [linear image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-linear-resource) are according to its [VkSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html)
- Otherwise, their accessed texel ranges share any of the same texel coordinates

The memory locations of an image overlap if those two ranges share any of the same texel coordinates in the same image aspects.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCopyImage is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

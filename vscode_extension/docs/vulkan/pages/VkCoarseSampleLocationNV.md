[**VkCoarseSampleLocationNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleLocationNV.html) — Structure specifying parameters controlling shading rate image usage

The `VkCoarseSampleLocationNV` structure identifies a specific pixel and [sample index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) for one of the coverage samples in a fragment that is larger than one pixel. This structure is defined as:

```c
// Provided by VK_NV_shading_rate_image
typedef struct VkCoarseSampleLocationNV {
    uint32_t pixelX;
    uint32_t pixelY;
    uint32_t sample;
} VkCoarseSampleLocationNV;
```

## Members

- `pixelX` is added to the x coordinate of the upper-leftmost pixel of each fragment to identify the pixel containing the coverage sample.
- `pixelY` is added to the y coordinate of the upper-leftmost pixel of each fragment to identify the pixel containing the coverage sample.
- `sample` is the number of the coverage sample in the pixel identified by `pixelX` and `pixelY`.

### Valid Usage

- `pixelX` **must** be less than the width (in pixels) of the fragment
- `pixelY` **must** be less than the height (in pixels) of the fragment
- `sample` **must** be less than the number of coverage samples in each pixel belonging to the fragment

## See Also

[VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html), [VkCoarseSampleOrderCustomNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleOrderCustomNV.html)

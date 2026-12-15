[**vkGetDeviceCombinedImageSamplerIndexNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceCombinedImageSamplerIndexNVX.html) — Get the handle for an image view and sampler index

To get the handle for a combined image sampler, call:

```c
// Provided by VK_NVX_image_view_handle
uint64_t vkGetDeviceCombinedImageSamplerIndexNVX(
    VkDevice device,
    uint64_t imageViewIndex,
    uint64_t samplerIndex);
```

## Parameters

- `device` is the logical device that will use the result handle.
- `imageViewIndex` is the index within the resource heap.
- `samplerIndex` is the index within the sampler heap.

## Description

Shaders take `imageViewIndex` and `samplerIndex`, and multiply them by [VkPhysicalDeviceDescriptorHeapPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapPropertiesEXT.html)::`imageDescriptorSize` and [VkPhysicalDeviceDescriptorHeapPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapPropertiesEXT.html)::`samplerDescriptorSize` respectively to obtain the descriptor offset in bytes.

## See Also

[VK\_NVX\_image\_view\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_image_view_handle.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)

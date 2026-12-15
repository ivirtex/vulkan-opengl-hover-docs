[**VkHostImageCopyFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBits.html) — Bitmask specifying additional copy parameters

Bits which **can** be set in [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html)::`flags`, [VkCopyImageToMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToMemoryInfo.html)::`flags`, and [VkCopyImageToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfo.html)::`flags`, specifying additional copy parameters are:

```c
// Provided by VK_VERSION_1_4
typedef enum VkHostImageCopyFlagBits {
    VK_HOST_IMAGE_COPY_MEMCPY_BIT = 0x00000001,
  // VK_HOST_IMAGE_COPY_MEMCPY is a legacy alias
    VK_HOST_IMAGE_COPY_MEMCPY = VK_HOST_IMAGE_COPY_MEMCPY_BIT,
  // Provided by VK_EXT_host_image_copy
    VK_HOST_IMAGE_COPY_MEMCPY_BIT_EXT = VK_HOST_IMAGE_COPY_MEMCPY_BIT,
  // Provided by VK_EXT_host_image_copy
  // VK_HOST_IMAGE_COPY_MEMCPY_EXT is a legacy alias
    VK_HOST_IMAGE_COPY_MEMCPY_EXT = VK_HOST_IMAGE_COPY_MEMCPY_BIT,
} VkHostImageCopyFlagBits;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkHostImageCopyFlagBits
typedef VkHostImageCopyFlagBits VkHostImageCopyFlagBitsEXT;
```

## Description

- [VK\_HOST\_IMAGE\_COPY\_MEMCPY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html) specifies that no memory layout swizzling is to be applied during data copy. For copies between memory and images, this flag indicates that image data in host memory is swizzled in exactly the same way as the image data on the device. Using this flag indicates that the implementations **may** use a simple memory copy to transfer the data between the host memory and the device memory. The format of the swizzled data in host memory is platform dependent and is not defined in the Specification.

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkHostImageCopyFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlags.html)

[**VkCopyCommandTransformInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyCommandTransformInfoQCOM.html) — Structure describing transform parameters of rotated copy command

The `VkCopyCommandTransformInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_rotated_copy_commands
typedef struct VkCopyCommandTransformInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkSurfaceTransformFlagBitsKHR transform;
} VkCopyCommandTransformInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `transform` is a [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html) value describing the transform to be applied.

## Description

Including this structure in the `pNext` chain of [VkBufferImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html) defines a rotation to be performed when copying between an image and a buffer. Including this structure in the `pNext` chain of [VkBlitImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html) defines a rotation to be performed when blitting between two images. If this structure is not specified in either case, the implementation behaves as if it was specified with a `transform` equal to [VK\_SURFACE\_TRANSFORM\_IDENTITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html).

Specifying a transform for a copy between an image and a buffer [rotates the region accessed in the image around the offset](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies-buffers-images-rotation-addressing). Specifying a transform for a blit performs a similar transform as described in [Image Blits with Scaling and Rotation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies-images-scaling-rotation).

Rotations other than [VK\_SURFACE\_TRANSFORM\_IDENTITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html) **can** only be specified for single-plane 2D images with a 1x1x1 [texel block extent](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility-classes).

### Valid Usage

- `transform` **must** be [VK\_SURFACE\_TRANSFORM\_IDENTITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), [VK\_SURFACE\_TRANSFORM\_ROTATE\_90\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), [VK\_SURFACE\_TRANSFORM\_ROTATE\_180\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), or [VK\_SURFACE\_TRANSFORM\_ROTATE\_270\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html)

## See Also

[VK\_QCOM\_rotated\_copy\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_rotated_copy_commands.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html)

[**VkRenderPassTransformBeginInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTransformBeginInfoQCOM.html) — Structure describing transform parameters of a render pass instance

To begin a render pass instance with [render pass transform](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vertexpostproc-renderpass-transform) enabled, add the [VkRenderPassTransformBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTransformBeginInfoQCOM.html) to the `pNext` chain of [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) structure passed to the [vkCmdBeginRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html) command specifying the render pass transform.

The `VkRenderPassTransformBeginInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_render_pass_transform
typedef struct VkRenderPassTransformBeginInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkSurfaceTransformFlagBitsKHR transform;
} VkRenderPassTransformBeginInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `transform` is a [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html) value describing the transform to be applied to rasterization.

### Valid Usage

- `transform` **must** be [VK\_SURFACE\_TRANSFORM\_IDENTITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), [VK\_SURFACE\_TRANSFORM\_ROTATE\_90\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), [VK\_SURFACE\_TRANSFORM\_ROTATE\_180\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html), or [VK\_SURFACE\_TRANSFORM\_ROTATE\_270\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html)
- [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html)::`renderPass` **must** have been created with [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html)::`flags` containing [VK\_RENDER\_PASS\_CREATE\_TRANSFORM\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateFlagBits.html)

## See Also

[VK\_QCOM\_render\_pass\_transform](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_render_pass_transform.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html)

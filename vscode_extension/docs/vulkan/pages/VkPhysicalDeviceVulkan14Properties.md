[**VkPhysicalDeviceVulkan14Properties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Properties.html) — Structure specifying physical device properties for functionality promoted to Vulkan 1.4

The `VkPhysicalDeviceVulkan14Properties` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPhysicalDeviceVulkan14Properties {
    VkStructureType sType;
    void* pNext;
    uint32_t lineSubPixelPrecisionBits;
    uint32_t maxVertexAttribDivisor;
    VkBool32 supportsNonZeroFirstInstance;
    uint32_t maxPushDescriptors;
    VkBool32 dynamicRenderingLocalReadDepthStencilAttachments;
    VkBool32 dynamicRenderingLocalReadMultisampledAttachments;
    VkBool32 earlyFragmentMultisampleCoverageAfterSampleCounting;
    VkBool32 earlyFragmentSampleMaskTestBeforeSampleCounting;
    VkBool32 depthStencilSwizzleOneSupport;
    VkBool32 polygonModePointSize;
    VkBool32 nonStrictSinglePixelWideLinesUseParallelogram;
    VkBool32 nonStrictWideLinesUseParallelogram;
    VkBool32 blockTexelViewCompatibleMultipleLayers;
    uint32_t maxCombinedImageSamplerDescriptorCount;
    VkBool32 fragmentShadingRateClampCombinerInputs;
    VkPipelineRobustnessBufferBehavior defaultRobustnessStorageBuffers;
    VkPipelineRobustnessBufferBehavior defaultRobustnessUniformBuffers;
    VkPipelineRobustnessBufferBehavior defaultRobustnessVertexInputs;
    VkPipelineRobustnessImageBehavior defaultRobustnessImages;
    uint32_t copySrcLayoutCount;
    VkImageLayout* pCopySrcLayouts;
    uint32_t copyDstLayoutCount;
    VkImageLayout* pCopyDstLayouts;
    uint8_t optimalTilingLayoutUUID[VK_UUID_SIZE];
    VkBool32 identicalMemoryTypeRequirements;
} VkPhysicalDeviceVulkan14Properties;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `lineSubPixelPrecisionBits` is the number of bits of subpixel precision in framebuffer coordinates xf and yf when rasterizing [line segments](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines).
- `maxVertexAttribDivisor` is the maximum value of the number of instances that will repeat the value of vertex attribute data when instanced rendering is enabled.
- `supportsNonZeroFirstInstance` specifies whether a non-zero value for the `firstInstance` parameter of [drawing commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing) is supported when [VkVertexInputBindingDivisorDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDivisorDescription.html)::`divisor` is not `1`.
- `maxPushDescriptors` is the maximum number of descriptors that **can** be used in a descriptor set layout created with [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PUSH\_DESCRIPTOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) set.
- `dynamicRenderingLocalReadDepthStencilAttachments` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the implementation supports local reads of depth/stencil attachments, [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) otherwise.
- `dynamicRenderingLocalReadMultisampledAttachments` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the implementation supports local reads of multisampled attachments, [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) otherwise.
- `earlyFragmentMultisampleCoverageAfterSampleCounting` is a boolean value indicating whether the [fragment shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-shader) and [multisample coverage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-covg) operations are performed after [sample counting](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-samplecount) for [fragment shaders](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-shader) with `EarlyFragmentTests` execution mode.
- `earlyFragmentSampleMaskTestBeforeSampleCounting` is a boolean value indicating whether the [sample mask test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-samplemask) operation is performed before [sample counting](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-samplecount) for [fragment shaders](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-shader) using the `EarlyFragmentTests` execution mode.
- `depthStencilSwizzleOneSupport` is a boolean indicating that depth/stencil texturing operations with [VK\_COMPONENT\_SWIZZLE\_ONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) have defined behavior.
- `polygonModePointSize` is a boolean value indicating whether the point size of the final rasterization of polygons with [VK\_POLYGON\_MODE\_POINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) is controlled by `PointSize`.
- `nonStrictSinglePixelWideLinesUseParallelogram` is a boolean value indicating whether non-strict lines with a width of 1.0 are rasterized as parallelograms or using Bresenham’s algorithm.
- `nonStrictWideLinesUseParallelogram` is a boolean value indicating whether non-strict lines with a width greater than 1.0 are rasterized as parallelograms or using Bresenham’s algorithm.
- `blockTexelViewCompatibleMultipleLayers` is a boolean value indicating that an implementation supports creating image views with [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) where the `layerCount` member of `subresourceRange` is greater than `1`.
- `maxCombinedImageSamplerDescriptorCount` is the maximum number of descriptors that the implementation uses for sampled images with [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion).
- `fragmentShadingRateClampCombinerInputs` is a boolean value indicating that an implementation clamps the inputs to [combiner operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-fragment-shading-rate-combining).
- `defaultRobustnessStorageBuffers` describes the behavior of out of bounds accesses made to storage buffers when no robustness features are enabled.
- `defaultRobustnessUniformBuffers` describes the behavior of out of bounds accesses made to uniform buffers when no robustness features are enabled.
- `defaultRobustnessVertexInputs` describes the behavior of out of bounds accesses made to vertex input attributes when no robustness features are enabled.
- `defaultRobustnessImages` describes the behavior of out of bounds accesses made to images when no robustness features are enabled.
- `copySrcLayoutCount` is an integer related to the number of image layouts for host copies from images available or queried, as described below.
- `pCopySrcLayouts` is a pointer to an array of [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) in which supported image layouts for use with host copy operations from images are returned.
- `copyDstLayoutCount` is an integer related to the number of image layouts for host copies to images available or queried, as described below.
- `pCopyDstLayouts` is a pointer to an array of [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) in which supported image layouts for use with host copy operations to images are returned.
- `optimalTilingLayoutUUID` is an array of [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) `uint8_t` values representing a universally unique identifier for the implementation’s swizzling layout of images created with [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html).
- `identicalMemoryTypeRequirements` indicates that specifying the [VK\_IMAGE\_USAGE\_HOST\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) flag in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage` does not affect the memory type requirements of the image.

If the `VkPhysicalDeviceVulkan14Properties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

These properties correspond to Vulkan 1.4 functionality.

## See Also

[VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkPipelineRobustnessBufferBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehavior.html), [VkPipelineRobustnessImageBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehavior.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

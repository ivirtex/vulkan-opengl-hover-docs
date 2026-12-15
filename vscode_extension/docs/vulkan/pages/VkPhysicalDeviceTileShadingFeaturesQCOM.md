[**VkPhysicalDeviceTileShadingFeaturesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTileShadingFeaturesQCOM.html) — Structure describing tile shading features that can be supported by an implementation

The `VkPhysicalDeviceTileShadingFeaturesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_shading
typedef struct VkPhysicalDeviceTileShadingFeaturesQCOM {
    VkStructureType sType;
    void* pNext;
    VkBool32 tileShading;
    VkBool32 tileShadingFragmentStage;
    VkBool32 tileShadingColorAttachments;
    VkBool32 tileShadingDepthAttachments;
    VkBool32 tileShadingStencilAttachments;
    VkBool32 tileShadingInputAttachments;
    VkBool32 tileShadingSampledAttachments;
    VkBool32 tileShadingPerTileDraw;
    VkBool32 tileShadingPerTileDispatch;
    VkBool32 tileShadingDispatchTile;
    VkBool32 tileShadingApron;
    VkBool32 tileShadingAnisotropicApron;
    VkBool32 tileShadingAtomicOps;
    VkBool32 tileShadingImageProcessing;
} VkPhysicalDeviceTileShadingFeaturesQCOM;
```

## Members

This structure describes the following features:

- `tileShading` indicates that the implementation supports [tile shading render pass](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading) instances.
- `tileShadingFragmentStage` indicates that the implementation supports tile shading in the fragment stage.
- `tileShadingColorAttachments` indicates that the implementation supports access to color attachments in a tile shader.
- `tileShadingDepthAttachments` indicates that the implementation supports access to depth aspect of depth stencil attachments.
- `tileShadingStencilAttachments` indicates that the implementation supports access to stencil aspect of depth stencil attachments.
- `tileShadingInputAttachments` indicates that the implementation supports access to input attachments.
- `tileShadingSampledAttachments` indicates that the implementation supports access to sampling of tile attachments.
- `tileShadingPerTileDraw` indicates that the implementation supports the recording of vkCmdDraw* commands when [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model) is enabled.
- `tileShadingPerTileDispatch` indicates that the implementation supports the recording of `vkCmdDispatch`* commands within those regions of a command buffer where the [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model) is enabled.
- `tileShadingDispatchTile` indicates that the implementation supports the recording of [vkCmdDispatchTileQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchTileQCOM.html) commands.
- `tileShadingApron` indicates that the implementation supports [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html)::`apronSize` value other than (0,0). See [Tiling Aprons](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading-aprons) for more information.
- `tileShadingAnisotropicApron` indicates that the implementation supports [VkRenderPassTileShadingCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTileShadingCreateInfoQCOM.html)::`apronSize` set to a value where `apronSize.width` differs from `apronSize.height`.
- `tileShadingAtomicOps` indicates that the implementation supports atomic operations on [tile attachment variables](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-tile-attachment).
- `tileShadingImageProcessing` indicates that the implementation supports [image processing operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-weightimage) with tile attachments.

## Description

If the `VkPhysicalDeviceTileShadingFeaturesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceTileShadingFeaturesQCOM`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_QCOM\_tile\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_shading.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

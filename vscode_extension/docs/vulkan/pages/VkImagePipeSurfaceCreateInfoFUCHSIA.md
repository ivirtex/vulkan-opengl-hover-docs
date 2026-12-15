[**VkImagePipeSurfaceCreateInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePipeSurfaceCreateInfoFUCHSIA.html) — Structure specifying parameters of a newly created ImagePipe surface object

The `VkImagePipeSurfaceCreateInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_imagepipe_surface
typedef struct VkImagePipeSurfaceCreateInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkImagePipeSurfaceCreateFlagsFUCHSIA flags;
    zx_handle_t imagePipeHandle;
} VkImagePipeSurfaceCreateInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `imagePipeHandle` is a `zx_handle_t` referring to the ImagePipe to associate with the surface.

### Valid Usage

- `imagePipeHandle` **must** be a valid `zx_handle_t`

## See Also

[VK\_FUCHSIA\_imagepipe\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_imagepipe_surface.html), [VkImagePipeSurfaceCreateFlagsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePipeSurfaceCreateFlagsFUCHSIA.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateImagePipeSurfaceFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImagePipeSurfaceFUCHSIA.html)

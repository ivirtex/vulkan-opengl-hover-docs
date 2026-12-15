[**VK_EXT_image_drm_format_modifier**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_drm_format_modifier.html) — device extension

## Description

This extension provides the ability to use *DRM format modifiers* with images, enabling Vulkan to better integrate with the Linux ecosystem of graphics, video, and display APIs.

Its functionality closely overlaps with `EGL_EXT_image_dma_buf_import_modifiers`[2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn2)^ and `EGL_MESA_image_dma_buf_export`[3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn3)^. Unlike the EGL extensions, this extension does not require the use of a specific handle type (such as a dma\_buf) for external memory and provides more explicit control of image creation.

## Introduction to DRM Format Modifiers

A *DRM format modifier* is a 64-bit, vendor-prefixed, semi-opaque unsigned integer. Most *modifiers* represent a concrete, vendor-specific tiling format for images. Some exceptions are `DRM_FORMAT_MOD_LINEAR` (which is not vendor-specific); `DRM_FORMAT_MOD_NONE` (which is an alias of `DRM_FORMAT_MOD_LINEAR` due to historical accident); and `DRM_FORMAT_MOD_INVALID` (which does not represent a tiling format). The *modifier’s* vendor prefix consists of the 8 most significant bits. The canonical list of *modifiers* and vendor prefixes is found in [`drm_fourcc.h`](https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/include/uapi/drm/drm_fourcc.h) in the Linux kernel source. The other dominant source of *modifiers* are vendor kernel trees.

One goal of *modifiers* in the Linux ecosystem is to enumerate for each vendor a reasonably sized set of tiling formats that are appropriate for images shared across processes, APIs, and/or devices, where each participating component may possibly be from different vendors. A non-goal is to enumerate all tiling formats supported by all vendors. Some tiling formats used internally by vendors are inappropriate for sharing; no *modifiers* should be assigned to such tiling formats.

Modifier values typically do not *describe* memory layouts. More precisely, a *modifier*'s lower 56 bits usually have no structure. Instead, modifiers *name* memory layouts; they name a small set of vendor-preferred layouts for image sharing. As a consequence, in each vendor namespace the modifier values are often sequentially allocated starting at 1.

Each *modifier* is usually supported by a single vendor and its name matches the pattern `{VENDOR}_FORMAT_MOD_*` or `DRM_FORMAT_MOD_{VENDOR}_*`. Examples are `I915_FORMAT_MOD_X_TILED` and `DRM_FORMAT_MOD_BROADCOM_VC4_T_TILED`. An exception is `DRM_FORMAT_MOD_LINEAR`, which is supported by most vendors.

Many APIs in Linux use *modifiers* to negotiate and specify the memory layout of shared images. For example, a Wayland compositor and Wayland client may, by relaying *modifiers* over the Wayland protocol `zwp_linux_dmabuf_v1`, negotiate a vendor-specific tiling format for a shared `wl_buffer`. The client may allocate the underlying memory for the `wl_buffer` with GBM, providing the chosen *modifier* to `gbm_bo_create_with_modifiers`. The client may then import the `wl_buffer` into Vulkan for producing image content, providing the resource’s dma\_buf to [VkImportMemoryFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryFdInfoKHR.html) and its *modifier* to [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html). The compositor may then import the `wl_buffer` into OpenGL for sampling, providing the resource’s dma\_buf and *modifier* to `eglCreateImage`. The compositor may also bypass OpenGL and submit the `wl_buffer` directly to the kernel’s display API, providing the dma\_buf and *modifier* through `drm_mode_fb_cmd2`.

## Format Translation

*Modifier*-capable APIs often pair *modifiers* with DRM formats, which are defined in [`drm_fourcc.h`](https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/include/uapi/drm/drm_fourcc.h). However, `VK_EXT_image_drm_format_modifier` uses [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) instead of DRM formats. The application must convert between [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and DRM format when it sends or receives a DRM format to or from an external API.

The mapping from [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) to DRM format is lossy. Therefore, when receiving a DRM format from an external API, often the application must use information from the external API to accurately map the DRM format to a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html). For example, DRM formats do not distinguish between RGB and sRGB (as of 2018-03-28); external information is required to identify the image’s color space.

The mapping between [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and DRM format is also incomplete. For some DRM formats there exist no corresponding Vulkan format, and for some Vulkan formats there exist no corresponding DRM format.

## Usage Patterns

Three primary usage patterns are intended for this extension:

- **Negotiation.** The application negotiates with *modifier*-aware, external components to determine sets of image creation parameters supported among all components.

  In the Linux ecosystem, the negotiation usually assumes the image is a 2D, single-sampled, non-mipmapped, non-array image; this extension permits that assumption but does not require it. The result of the negotiation usually resembles a set of tuples such as *(drmFormat, drmFormatModifier)*, where each participating component supports all tuples in the set.

  Many details of this negotiation - such as the protocol used during negotiation, the set of image creation parameters expressible in the protocol, and how the protocol chooses which process and which API will create the image - are outside the scope of this extension.

  In this extension, [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) with [VkDrmFormatModifierPropertiesListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesListEXT.html) serves a primary role during the negotiation, and [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) with [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html) serves a secondary role.
- **Import.** The application imports an image with a *modifier*.

  In this pattern, the application receives from an external source the image’s memory and its creation parameters, which are often the result of the negotiation described above. Some image creation parameters are implicitly defined by the external source; for example, [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) is often assumed. Some image creation parameters are usually explicit, such as the image’s `format`, `drmFormatModifier`, and `extent`; and each plane’s `offset` and `rowPitch`.

  Before creating the image, the application first verifies that the physical device supports the received creation parameters by querying [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) with [VkDrmFormatModifierPropertiesListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesListEXT.html) and [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) with [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html). Then the application creates the image by chaining [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html) and [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html) onto [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html).
- **Export.** The application creates an image and allocates its memory. Then the application exports to *modifier*-aware consumers the image’s memory handles; its creation parameters; its *modifier*; and the [`offset`](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html), [`size`](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html), and [`rowPitch`](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html) of each *memory plane*.

  In this pattern, the Vulkan device is the authority for the image; it is the allocator of the image’s memory and the decider of the image’s creation parameters. When choosing the image’s creation parameters, the application usually chooses a tuple *(format, drmFormatModifier)* from the result of the negotiation described above. The negotiation’s result often contains multiple tuples that share the same format but differ in their *modifier*. In this case, the application should defer the choice of the image’s *modifier* to the Vulkan implementation by providing all such *modifiers* to [VkImageDrmFormatModifierListCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierListCreateInfoEXT.html)::`pDrmFormatModifiers`; and the implementation should choose from `pDrmFormatModifiers` the optimal *modifier* in consideration with the other image parameters.

  The application creates the image by chaining [VkImageDrmFormatModifierListCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierListCreateInfoEXT.html) and [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html) onto [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html). The protocol and APIs by which the application will share the image with external consumers will likely determine the value of [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html)::`handleTypes`. The implementation chooses for the image an optimal *modifier* from [VkImageDrmFormatModifierListCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierListCreateInfoEXT.html)::`pDrmFormatModifiers`. The application then queries the implementation-chosen *modifier* with [vkGetImageDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageDrmFormatModifierPropertiesEXT.html), and queries the memory layout of each plane with [vkGetImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html).

  The application then allocates the image’s memory with [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html), adding chained extending structures for external memory; binds it to the image; and exports the memory, for example, with [vkGetMemoryFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryFdKHR.html).

  Finally, the application sends the image’s creation parameters, its *modifier*, its per-plane memory layout, and the exported memory handle to the external consumers. The details of how the application transmits this information to external consumers is outside the scope of this extension.

## Prior Art

Extension `EGL_EXT_image_dma_buf_import`[1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn1)^ introduced the ability to create an `EGLImage` by importing for each plane a dma\_buf, offset, and row pitch.

Later, extension `EGL_EXT_image_dma_buf_import_modifiers`[2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn2)^ introduced the ability to query which combination of formats and *modifiers* the implementation supports and to specify *modifiers* during creation of the `EGLImage`.

Extension `EGL_MESA_image_dma_buf_export`[3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn3)^ is the inverse of `EGL_EXT_image_dma_buf_import_modifiers`.

The Linux kernel modesetting API (KMS), when configuring the display’s framebuffer with `struct drm_mode_fb_cmd2`[4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn4)^, allows one to specify the framebuffer’s *modifier* as well as a per-plane memory handle, offset, and row pitch.

GBM, a graphics buffer manager for Linux, allows creation of a `gbm_bo` (that is, a graphics *buffer object*) by importing data similar to that in `EGL_EXT_image_dma_buf_import_modifiers`[1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn1)^; and symmetrically allows exporting the same data from the `gbm_bo`. See the references to *modifier* and *plane* in `gbm.h`[5](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VK_EXT_image_drm_format_modifier-fn5)^.

## New Commands

- [vkGetImageDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageDrmFormatModifierPropertiesEXT.html)

## New Structures

- [VkDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesEXT.html)
- [VkImageDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierPropertiesEXT.html)
- Extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html):

  - [VkDrmFormatModifierPropertiesListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesListEXT.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html)
  - [VkImageDrmFormatModifierListCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierListCreateInfoEXT.html)
- Extending [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- [VkDrmFormatModifierProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierProperties2EXT.html)
- Extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html):

  - [VkDrmFormatModifierPropertiesList2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesList2EXT.html)

## New Enum Constants

- `VK_EXT_IMAGE_DRM_FORMAT_MODIFIER_EXTENSION_NAME`
- `VK_EXT_IMAGE_DRM_FORMAT_MODIFIER_SPEC_VERSION`
- Extending [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html):

  - [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_0\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_1\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_2\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_3\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- Extending [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html):

  - [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_INVALID\_DRM\_FORMAT\_MODIFIER\_PLANE\_LAYOUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DRM\_FORMAT\_MODIFIER\_PROPERTIES\_LIST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_DRM\_FORMAT\_MODIFIER\_EXPLICIT\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_DRM\_FORMAT\_MODIFIER\_LIST\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_DRM\_FORMAT\_MODIFIER\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_DRM\_FORMAT\_MODIFIER\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DRM\_FORMAT\_MODIFIER\_PROPERTIES\_LIST\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

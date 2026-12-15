[**VK_KHR_multiview**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_multiview.html) — device extension

## Description

This extension has the same goal as the OpenGL ES `GL_OVR_multiview` extension. Multiview is a rendering technique originally designed for VR where it is more efficient to record a single set of commands to be executed with slightly different behavior for each “view”.

It includes a concise way to declare a render pass with multiple views, and gives implementations freedom to render the views in the most efficient way possible. This is done with a multiview configuration specified during [render pass](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass) creation with the [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html) passed into [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html)::`pNext`.

This extension enables the use of the [`SPV_KHR_multiview`](https://github.khronos.org/SPIRV-Registry/extensions/KHR/SPV_KHR_multiview.html) shader extension, which adds a new `ViewIndex` built-in type that allows shaders to control what to do for each view. If using GLSL there is also the [`GL_EXT_multiview`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/ext/GL_EXT_multiview.txt) extension that introduces a `highp int gl_ViewIndex;` built-in variable for vertex, tessellation, geometry, and fragment shaders.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMultiviewFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiviewFeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMultiviewPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiviewPropertiesKHR.html)
- Extending [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html):

  - [VkRenderPassMultiviewCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfoKHR.html)

## New Enum Constants

- `VK_KHR_MULTIVIEW_EXTENSION_NAME`
- `VK_KHR_MULTIVIEW_SPEC_VERSION`
- Extending [VkDependencyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html):

  - [VK\_DEPENDENCY\_VIEW\_LOCAL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MULTIVIEW\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MULTIVIEW\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_MULTIVIEW\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New Built-In Variables

- [`ViewIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-viewindex)

## New SPIR-V Capabilities

- [`MultiView`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-MultiView)

## Additional Resources

- ['NVIDIA blog post'](https://devblogs.nvidia.com/turing-multi-view-rendering-vrworks)
- ['ARM blog post'](https://developer.arm.com/community/arm-community-blogs/b/mobile-graphics-and-gaming-blog/posts/optimizing-virtual-reality-understanding-multiview)

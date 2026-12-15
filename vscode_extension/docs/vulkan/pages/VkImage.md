[**VkImage**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) — Opaque handle to an image object

Images are specialized resources that have multi-dimensional access, as outlined in the [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#images](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#images) chapter. Images **can** be used for various purposes, such as [rendering attachments](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass), [for copy operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies), or accessed through shaders via [resource descriptors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors).

Images are represented by `VkImage` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkImage)
```

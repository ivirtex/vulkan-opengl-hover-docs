[**VK_EXT_non_seamless_cube_map**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_non_seamless_cube_map.html) — device extension

## Description

This extension provides functionality to disable [cube map edge handling](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-cubemapedge) on a per sampler level which matches the behavior of other graphics APIs.

This extension may be useful for building translation layers for those APIs or for porting applications that rely on this cube map behavior.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceNonSeamlessCubeMapFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceNonSeamlessCubeMapFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_NON_SEAMLESS_CUBE_MAP_EXTENSION_NAME`
- `VK_EXT_NON_SEAMLESS_CUBE_MAP_SPEC_VERSION`
- Extending [VkSamplerCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html):

  - [VK\_SAMPLER\_CREATE\_NON\_SEAMLESS\_CUBE\_MAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_NON\_SEAMLESS\_CUBE\_MAP\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

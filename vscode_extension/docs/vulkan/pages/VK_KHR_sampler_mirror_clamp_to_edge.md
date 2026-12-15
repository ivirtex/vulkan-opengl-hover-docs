[**VK_KHR_sampler_mirror_clamp_to_edge**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_mirror_clamp_to_edge.html) — device extension

## Description

`VK_KHR_sampler_mirror_clamp_to_edge` extends the set of sampler address modes to include an additional mode ([VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html)) that effectively uses a texture map twice as large as the original image in which the additional half of the new image is a mirror image of the original image.

This new mode relaxes the need to generate images whose opposite edges match by using the original image to generate a matching “mirror image”. This mode allows the texture to be mirrored only once in the negative s, t, and r directions.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2. However, if Vulkan 1.2 is supported and this extension is not, the [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) is optional. Since the original extension did not use an author suffix on the enum [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html), it is used by both core and extension implementations.

## New Enum Constants

- `VK_KHR_SAMPLER_MIRROR_CLAMP_TO_EDGE_EXTENSION_NAME`
- `VK_KHR_SAMPLER_MIRROR_CLAMP_TO_EDGE_SPEC_VERSION`
- Extending [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html):

  - [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html)
  - [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html)

## Example

Creating a sampler with the new address mode in each dimension

```c++
    VkSamplerCreateInfo createInfo =
    {
        .sType = VK_STRUCTURE_TYPE_SAMPLER_CREATE_INFO,
        // Other members set to application-desired values
    };

    createInfo.addressModeU = VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE;
    createInfo.addressModeV = VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE;
    createInfo.addressModeW = VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE;

    VkSampler sampler;
    VkResult result = vkCreateSampler(
        device,
        &createInfo,
        &sampler);
```

#!/bin/bash

branch=`git branch|grep '^*'|sed 's/^\* //g'|sed -E 's/^\(HEAD detached at //g'|sed -E 's/\)$//g'`
project=`basename \`pwd\``

docker container stop ${project}
docker container rm ${project}

# only reachable from the host (through the reverse proxy): TRUSTED_PROXIES in the docker config trusts the docker networks.
docker run -itd --name ${project} -p 127.0.0.1:3457:3457 ${project}:${branch}
